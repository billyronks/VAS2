package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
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
)

type flow struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Type    string                 `json:"type"`
	Version string                 `json:"version"`
	Graph   map[string]interface{} `json:"graph"`
	Updated time.Time              `json:"updatedAt"`
}

type session struct {
	ID        string    `json:"id"`
	FlowID    string    `json:"flowId"`
	TenantID  string    `json:"tenantId"`
	Channel   string    `json:"channel"`
	StartedAt time.Time `json:"startedAt"`
	Status    string    `json:"status"`
}

type gatewayState struct {
	sync.RWMutex
	flows    map[string]flow
	sessions map[string]session
}

func newGatewayState() *gatewayState {
	return &gatewayState{flows: map[string]flow{}, sessions: map[string]session{}}
}

func (s *gatewayState) upsertFlow(f flow) flow {
	s.Lock()
	defer s.Unlock()
	if f.ID == "" {
		f.ID = generateID()
	}
	f.Updated = time.Now().UTC()
	s.flows[f.ID] = f
	return f
}

func (s *gatewayState) listFlows() []flow {
	s.RLock()
	defer s.RUnlock()
	result := make([]flow, 0, len(s.flows))
	for _, f := range s.flows {
		result = append(result, f)
	}
	return result
}

func (s *gatewayState) startSession(flowID, tenantID, channel string) session {
	s.Lock()
	defer s.Unlock()
	sess := session{ID: generateID(), FlowID: flowID, TenantID: tenantID, Channel: channel, StartedAt: time.Now().UTC(), Status: "active"}
	s.sessions[sess.ID] = sess
	return sess
}

func (s *gatewayState) listSessions() []session {
	s.RLock()
	defer s.RUnlock()
	result := make([]session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		result = append(result, sess)
	}
	return result
}

func main() {
	cfg, err := config.FromEnv("INTERACTIVE_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	secret := os.Getenv("INTERACTIVE_JWT_SECRET")
	authValidator := auth.Validator{Issuer: cfg.JWTIssuer, Audiences: cfg.AllowedAudiences, Secret: []byte(secret)}

	state := newGatewayState()
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.interactive.events", cfg.ServiceName)
	defer producer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	mux.Handle("/api/v1/flows", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, state.listFlows())
		case http.MethodPost:
			var payload flow
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			flow := state.upsertFlow(payload)
			respondWithStatus(w, flow, http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	})))

	mux.Handle("/api/v1/flows/publish", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			FlowID   string `json:"flowId"`
			TenantID string `json:"tenantId"`
			Channel  string `json:"channel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		sess := state.startSession(payload.FlowID, payload.TenantID, payload.Channel)
		_ = producer.Publish(r.Context(), []byte(sess.FlowID), mustJSON(sess))
		respondWithStatus(w, map[string]string{"sessionId": sess.ID, "status": sess.Status}, http.StatusAccepted)
	})))

	mux.Handle("/api/v1/sessions", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		respondJSON(w, state.listSessions())
	})))

    // Start WebSocket Hub
    go hub.run()
    go broadcastStats(state)

    // WebSocket Endpoint
    mux.HandleFunc("/ws/stats", handleStatsWebSocket)

    // Stats Endpoint (No Auth for Dashboard consistency/simplicity in this demo)
    mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.NotFound(w, r)
            return
        }
        flows := state.listFlows()
        sessions := state.listSessions()
        stats := map[string]int{
            "flows_count":     len(flows),
            "active_sessions": len(sessions),
        }
        respondJSON(w, stats)
    })

    // Apply CORS
    handler := enableCORS(mux)

	tlsConfig := loadTLSConfig(cfg)
	httpServer := server.NewHTTPServer(handler, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc", "error", err)
		return
	}

	grpcSvc := &flowService{state: state, producer: producer}
	grpcServer.Server.RegisterService(&flowServiceDesc, grpcSvc)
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

func mustJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

type flowService struct {
	state    *gatewayState
	producer *messaging.Producer
}

func (f *flowService) ListFlows(ctx context.Context, _ *structpb.Struct) (*structpb.Struct, error) {
	flows := f.state.listFlows()
	data := make([]interface{}, 0, len(flows))
	for _, fl := range flows {
		data = append(data, map[string]interface{}{
			"id":      fl.ID,
			"name":    fl.Name,
			"type":    fl.Type,
			"version": fl.Version,
			"updated": fl.Updated.Format(time.RFC3339),
		})
	}
	return structpb.NewStruct(map[string]interface{}{"flows": data})
}

func (f *flowService) PublishFlow(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	flowID := payload.GetFields()["flowId"].GetStringValue()
	tenantID := payload.GetFields()["tenantId"].GetStringValue()
	channel := payload.GetFields()["channel"].GetStringValue()
	sess := f.state.startSession(flowID, tenantID, channel)
	_ = f.producer.Publish(ctx, []byte(sess.FlowID), mustJSON(sess))
	return structpb.NewStruct(map[string]interface{}{"sessionId": sess.ID, "status": sess.Status})
}

var flowServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.interactive.v1.FlowService",
	HandlerType: nil,
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListFlows",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*flowService).ListFlows(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.interactive.v1.FlowService/ListFlows"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*flowService).ListFlows(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
		{
			MethodName: "PublishFlow",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*flowService).PublishFlow(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.interactive.v1.FlowService/PublishFlow"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*flowService).PublishFlow(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
}
