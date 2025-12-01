package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/project-catalyst/pkg/auth"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
	"github.com/project-catalyst/services/firewall-service/internal/engine"
	"github.com/project-catalyst/services/firewall-service/internal/fraud"
)

type firewallPolicy struct {
	ID      string                   `json:"id"`
	Name    string                   `json:"name"`
	Rules   []map[string]interface{} `json:"rules"`
	Enabled bool                     `json:"enabled"`
}

type incident struct {
	ID          string    `json:"id"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	DetectedAt  time.Time `json:"detectedAt"`
}

type firewallState struct {
	sync.RWMutex
	policies      map[string]firewallPolicy
	incidents     []incident
	engine        *engine.Engine
	fraudDetector *fraud.Detector
}

func newFirewallState() *firewallState {
	return &firewallState{
		policies:      map[string]firewallPolicy{},
		incidents:     []incident{},
		engine:        engine.NewEngine(5 * time.Minute),
		fraudDetector: fraud.NewDetector(1*time.Minute, 100), // 100 msgs per minute threshold
	}
}

func (s *firewallState) upsertPolicy(p firewallPolicy) firewallPolicy {
	s.Lock()
	defer s.Unlock()
	if p.ID == "" {
		p.ID = generateID()
	}
	s.policies[p.ID] = p
	
	// Reconfigure engine
	var rules []engine.Rule
	for _, pol := range s.policies {
		if !pol.Enabled {
			continue
		}
		// Convert map rules to engine.Rule
		// This is a simplified conversion for the prototype
		for _, r := range pol.Rules {
			rule := engine.Rule{
				ID:          p.ID, // Using Policy ID as Rule ID group
				Description: p.Name,
				Action:      engine.ActionAllow, // Default
			}
			if act, ok := r["action"].(string); ok {
				rule.Action = engine.Action(act)
			}
			if src, ok := r["source_prefix"].(string); ok {
				rule.SourcePrefix = src
			}
			if dst, ok := r["destination"].(string); ok {
				rule.Destination = dst
			}
			rules = append(rules, rule)
		}
	}
	s.engine.Configure(rules, nil)
	
	return p
}

func (s *firewallState) listPolicies() []firewallPolicy {
	s.RLock()
	defer s.RUnlock()
	res := make([]firewallPolicy, 0, len(s.policies))
	for _, p := range s.policies {
		res = append(res, p)
	}
	return res
}

func (s *firewallState) addIncident(i incident) {
	s.Lock()
	defer s.Unlock()
	s.incidents = append(s.incidents, i)
}

func (s *firewallState) filterIncidents(query url.Values) []incident {
	s.RLock()
	defer s.RUnlock()
	severity := query.Get("severity")
	status := query.Get("status")
	res := []incident{}
	for _, i := range s.incidents {
		if severity != "" && i.Severity != severity {
			continue
		}
		if status != "" && i.Status != status {
			continue
		}
		res = append(res, i)
	}
	return res
}

func main() {
	cfg, err := config.FromEnv("FIREWALL_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	secret := os.Getenv("FIREWALL_JWT_SECRET")
	authValidator := auth.Validator{Issuer: cfg.JWTIssuer, Audiences: cfg.AllowedAudiences, Secret: []byte(secret)}

	state := newFirewallState()
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.firewall.alerts", cfg.ServiceName)
	defer producer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	mux.Handle("/api/v1/policies", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, state.listPolicies())
		case http.MethodPost:
			var payload firewallPolicy
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			policy := state.upsertPolicy(payload)
			respondWithStatus(w, policy, http.StatusAccepted)
		default:
			http.NotFound(w, r)
		}
	})))

	mux.Handle("/api/v1/incidents", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		respondJSON(w, state.filterIncidents(r.URL.Query()))
	})))

	tlsConfig := loadTLSConfig(cfg)
	httpServer := server.NewHTTPServer(mux, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc", "error", err)
		return
	}

	grpcSvc := &policyService{state: state, producer: producer}
	grpcServer.Server.RegisterService(&policyServiceDesc, grpcSvc)
	metrics := observability.NewMetricsServer()

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		if err := httpServer.Start(ctx, logger); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http", "error", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := grpcServer.Start(ctx, logger); err != nil {
			logger.Error("grpc", "error", err)
		}
	}()

	go func() {
		defer wg.Done()
		metricsAddr := addrFromPort(cfg.MetricsPort)
		logger.Info("metrics", "addr", metricsAddr)
		if err := metrics.Serve(ctx, metricsAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics", "error", err)
		}
	}()

	wg.Wait()
	logger.Info("shutdown complete")
}

func loadTLSConfig(cfg config.ServiceConfig) *tls.Config {
	if cfg.TLSCertPath == "" || cfg.TLSKeyPath == "" {
		return nil
	}
	cert, err := tls.LoadX509KeyPair(cfg.TLSCertPath, cfg.TLSKeyPath)
	if err != nil {
		panic(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}
}

func addrFromPort(port int) string { return ":" + strconv.Itoa(port) }

func respondJSON(w http.ResponseWriter, payload interface{}) {
	respondWithStatus(w, payload, http.StatusOK)
}

func respondWithStatus(w http.ResponseWriter, payload interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func generateID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

type policyService struct {
	state    *firewallState
	producer *messaging.Producer
}

func (p *policyService) UpsertPolicy(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	name := payload.GetFields()["name"].GetStringValue()
	enabled := payload.GetFields()["enabled"].GetBoolValue()
	rulesField := payload.GetFields()["rules"]
	rules := []map[string]interface{}{}
	if rulesField != nil {
		for _, item := range rulesField.GetListValue().AsSlice() {
			if m, ok := item.(map[string]interface{}); ok {
				rules = append(rules, m)
			}
		}
	}
	policy := firewallPolicy{ID: payload.GetFields()["id"].GetStringValue(), Name: name, Enabled: enabled, Rules: rules}
	policy = p.state.upsertPolicy(policy)
	_ = p.producer.Publish(ctx, []byte(policy.ID), mustJSON(policy))
	return structpb.NewStruct(map[string]interface{}{"id": policy.ID, "status": "accepted"})
}

func (p *policyService) ListPolicies(ctx context.Context, _ *structpb.Struct) (*structpb.Struct, error) {
	policies := p.state.listPolicies()
	data := make([]interface{}, 0, len(policies))
	for _, pol := range policies {
		data = append(data, map[string]interface{}{
			"id":      pol.ID,
			"name":    pol.Name,
			"enabled": pol.Enabled,
			"rules":   pol.Rules,
		})
	}
	return structpb.NewStruct(map[string]interface{}{"policies": data})
}

func mustJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

var policyServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.firewall.v1.PolicyService",
	HandlerType: (*policyService)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListPolicies",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*policyService).ListPolicies(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.firewall.v1.PolicyService/ListPolicies"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*policyService).ListPolicies(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
		{
			MethodName: "UpsertPolicy",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*policyService).UpsertPolicy(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.firewall.v1.PolicyService/UpsertPolicy"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*policyService).UpsertPolicy(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
}
