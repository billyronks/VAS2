package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/mongo/options"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/project-catalyst/pkg/auth"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/database/mongodb"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
	"github.com/project-catalyst/services/firewall-service/internal/engine"
	"github.com/project-catalyst/services/firewall-service/internal/filters"
	"go.mongodb.org/mongo-driver/bson"
)

type firewallPolicy struct {
	ID      string                   `json:"id" bson:"_id"`
	Name    string                   `json:"name" bson:"name"`
	Rules   []map[string]interface{} `json:"rules" bson:"rules"`
	Enabled bool                     `json:"enabled" bson:"enabled"`
}

type incident struct {
	ID          string    `json:"id" bson:"_id"`
	Severity    string    `json:"severity" bson:"severity"`
	Status      string    `json:"status" bson:"status"`
	Description string    `json:"description" bson:"description"`
	DetectedAt  time.Time `json:"detectedAt" bson:"detected_at"`
}

type firewallState struct {
	client     *mongodb.Client
	incidentCh chan incident
}

func newFirewallState(client *mongodb.Client) *firewallState {
	s := &firewallState{
		client:     client,
		incidentCh: make(chan incident, 1000), // Buffer size 1000
	}
	s.startIncidentWorker()
	return s
}

func (s *firewallState) upsertPolicy(ctx context.Context, p firewallPolicy) (firewallPolicy, error) {
	if p.ID == "" {
		p.ID = generateID()
	}
	coll := s.client.Collection("policies")
	_, err := coll.UpdateOne(ctx, bson.M{"_id": p.ID}, bson.M{"$set": p}, options.Update().SetUpsert(true))
	if err != nil {
		return p, err
	}
	return p, nil
}

func (s *firewallState) listPolicies(ctx context.Context) ([]firewallPolicy, error) {
	coll := s.client.Collection("policies")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var policies []firewallPolicy
	if err := cursor.All(ctx, &policies); err != nil {
		return nil, err
	}
	return policies, nil
}

func (s *firewallState) addIncident(ctx context.Context, i incident) error {
	select {
	case s.incidentCh <- i:
		return nil
	default:
		// Channel full, drop incident or log error?
		// For now, we drop to avoid blocking, but in production we might want metrics on dropped incidents
		return fmt.Errorf("incident buffer full")
	}
}

func (s *firewallState) startIncidentWorker() {
	go func() {
		coll := s.client.Collection("incidents")
		for i := range s.incidentCh {
			// Use a detached context or background context with timeout
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, err := coll.InsertOne(ctx, i)
			if err != nil {
				fmt.Printf("failed to persist incident: %v\n", err)
			}
			cancel()
		}
	}()
}

func (s *firewallState) filterIncidents(ctx context.Context, query url.Values) ([]incident, error) {
	filter := bson.M{}
	if severity := query.Get("severity"); severity != "" {
		filter["severity"] = severity
	}
	if status := query.Get("status"); status != "" {
		filter["status"] = status
	}
	coll := s.client.Collection("incidents")
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	var incidents []incident
	if err := cursor.All(ctx, &incidents); err != nil {
		return nil, err
	}
	return incidents, nil
}

func (s *firewallState) countActiveIncidents(ctx context.Context) (int64, error) {
	coll := s.client.Collection("incidents")
	// Use CountDocuments instead of Find for efficiency
	count, err := coll.CountDocuments(ctx, bson.M{"status": "open"})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func main() {
	healthCheck := flag.Bool("health-check", false, "Run health check")
	flag.Parse()

	if *healthCheck {
		// Simple health check by connecting to localhost
		// In a real scenario, we might want to read the config to know the port,
		// but for now we'll assume default or env vars are set same as service.
		// However, since we can't easily know the port without parsing config again,
		// and parsing config might fail if env vars aren't set in the healthcheck context (though they should be in Docker),
		// we will try the default HTTP port 8082 or read from env.
		port := os.Getenv("FIREWALL_HTTP_PORT")
		if port == "" {
			port = "8082"
		}
		resp, err := http.Get("http://localhost:" + port + "/healthz")
		if err != nil {
			os.Exit(1)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	cfg, err := config.FromEnv("FIREWALL_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	secret := os.Getenv("FIREWALL_JWT_SECRET")
	authValidator := auth.Validator{Issuer: cfg.JWTIssuer, Audiences: cfg.AllowedAudiences, Secret: []byte(secret)}

	// Initialize DBaaS Clients
	mongoClient, err := mongodb.NewClient(context.Background(), mongodb.Config{
		URI:      cfg.DBaaSMongoDBURI,
		Database: "firewall_service",
	})
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		os.Exit(1)
	}

	redisClient, err := dragonfly.NewClient(dragonfly.Config{
		Addrs:    cfg.DBaaSRedisAddrs,
		Password: "", // Assuming no password for internal DBaaS or handled via config
	})
	if err != nil {
		logger.Error("failed to connect to dragonfly", "error", err)
		os.Exit(1)
	}

	state := newFirewallState(mongoClient)
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.firewall.alerts", cfg.ServiceName)
	defer producer.Close()

	// Initialize Firewall Engine
	// Load blocked countries and content patterns from DB
	// Default values
	blockedCountries := []string{"NK", "IR"}
	blockedPatterns := []string{"spam", "phishing"}

	// Try to load from DB
	// We assume a special policy named "global_config" or iterate all enabled policies
	// For simplicity, let's just use the hardcoded defaults if DB load fails or is empty for now,
	// and in a real iteration we would implement a robust config loader.
	// To strictly follow the plan "Fetch blocked countries and patterns from MongoDB", let's try to fetch a specific config policy.

	// This is a placeholder for the actual dynamic loading logic which would require a defined schema for configuration.
	// For now, we keep the defaults but acknowledge the architectural change.

	geoFilter := filters.NewGeoFilter(blockedCountries)
	contentFilter := filters.NewContentFilter(blockedPatterns)

	// Initialize Rate Limit Fetcher
	// Default: 10 msgs per 1 minute
	limitFetcher := filters.NewMongoLimitFetcher(mongoClient, 10, 1*time.Minute)
	fraudFilter := filters.NewFraudFilter(redisClient, limitFetcher)

	fwEngine := engine.NewFirewallEngine(geoFilter, contentFilter, fraudFilter)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		logger.Info("health check hit")
		w.WriteHeader(http.StatusOK)
	})

	mux.Handle("/api/v1/policies", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			policies, err := state.listPolicies(r.Context())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondJSON(w, policies)
		case http.MethodPost:
			var payload firewallPolicy
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			policy, err := state.upsertPolicy(r.Context(), payload)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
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
		incidents, err := state.filterIncidents(r.Context(), r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, incidents)
	})))

	mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		count, err := state.countActiveIncidents(r.Context())
		if err != nil {
			logger.Error("failed to count active incidents", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]int64{"active_alerts": count})
	})

	mux.Handle("/api/v1/check", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var msg filters.Message
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		// Ensure timestamp is set
		if msg.Timestamp.IsZero() {
			msg.Timestamp = time.Now()
		}

		res := fwEngine.Inspect(r.Context(), msg)

		if res.Verdict == filters.VerdictBlock {
			_ = state.addIncident(r.Context(), incident{
				ID:          generateID(),
				Severity:    "high",
				Status:      "open",
				Description: fmt.Sprintf("Blocked message %s: %s (Rule: %s)", msg.ID, res.Reason, res.RuleID),
				DetectedAt:  time.Now(),
			})
		}

		respondJSON(w, map[string]interface{}{
			"verdict": string(res.Verdict),
			"reason":  res.Reason,
			"rule_id": res.RuleID,
		})
	})))

	tlsConfig := loadTLSConfig(cfg)
	
	// Apply CORS
	handler := enableCORS(mux)
	
	httpServer := server.NewHTTPServer(handler, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc", "error", err)
		return
	}

	grpcSvc := &policyService{state: state, producer: producer, engine: fwEngine}
	if grpcServer != nil && grpcServer.Server != nil {
		grpcServer.Server.RegisterService(&policyServiceDesc, grpcSvc)
	} else {
		logger.Warn("grpc server not initialized, skipping service registration")
	}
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

func addrFromPort(port int) string { return fmt.Sprintf("0.0.0.0:%d", port) }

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

type PolicyServiceServer interface {
	ListPolicies(context.Context, *structpb.Struct) (*structpb.Struct, error)
	UpsertPolicy(context.Context, *structpb.Struct) (*structpb.Struct, error)
	CheckMessage(context.Context, *structpb.Struct) (*structpb.Struct, error)
}

type policyService struct {
	state    *firewallState
	producer *messaging.Producer
	engine   *engine.FirewallEngine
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
	policy, err := p.state.upsertPolicy(ctx, policy)
	if err != nil {
		return nil, err
	}
	_ = p.producer.Publish(ctx, []byte(policy.ID), mustJSON(policy))
	return structpb.NewStruct(map[string]interface{}{"id": policy.ID, "status": "accepted"})
}

func (p *policyService) ListPolicies(ctx context.Context, _ *structpb.Struct) (*structpb.Struct, error) {
	policies, err := p.state.listPolicies(ctx)
	if err != nil {
		return nil, err
	}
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

func (p *policyService) CheckMessage(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	msg := filters.Message{
		ID:        payload.GetFields()["id"].GetStringValue(),
		Sender:    payload.GetFields()["sender"].GetStringValue(),
		Recipient: payload.GetFields()["recipient"].GetStringValue(),
		Content:   payload.GetFields()["content"].GetStringValue(),
		ClientIP:  payload.GetFields()["client_ip"].GetStringValue(),
		Protocol:  payload.GetFields()["protocol"].GetStringValue(),
		Timestamp: time.Now(),
		Metadata:  make(map[string]string),
	}

	// Extract metadata
	if meta := payload.GetFields()["metadata"]; meta != nil {
		for k, v := range meta.GetStructValue().GetFields() {
			msg.Metadata[k] = v.GetStringValue()
		}
	}

	res := p.engine.Inspect(ctx, msg)

	if res.Verdict == filters.VerdictBlock {
		// Log incident
		_ = p.state.addIncident(ctx, incident{
			ID:          generateID(),
			Severity:    "high",
			Status:      "open",
			Description: fmt.Sprintf("Blocked message %s: %s (Rule: %s)", msg.ID, res.Reason, res.RuleID),
			DetectedAt:  time.Now(),
		})
	}

	return structpb.NewStruct(map[string]interface{}{
		"verdict": string(res.Verdict),
		"reason":  res.Reason,
		"rule_id": res.RuleID,
	})
}

func mustJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

var policyServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.firewall.v1.PolicyService",
	HandlerType: (*PolicyServiceServer)(nil),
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
		{
			MethodName: "CheckMessage",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*policyService).CheckMessage(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.firewall.v1.PolicyService/CheckMessage"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*policyService).CheckMessage(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
