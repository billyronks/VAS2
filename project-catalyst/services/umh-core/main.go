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

type routePolicy struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Priority int                    `json:"priority"`
	Criteria map[string]interface{} `json:"criteria"`
	Actions  map[string]interface{} `json:"actions"`
}

type messageRequest struct {
	ID          string                 `json:"id"`
	TenantID    string                 `json:"tenantId"`
	Channel     string                 `json:"channel"`
	Destination string                 `json:"destination"`
	Payload     map[string]interface{} `json:"payload"`
	Metadata    map[string]interface{} `json:"metadata"`
	Status      string                 `json:"status"`
	AcceptedAt  time.Time              `json:"acceptedAt"`
}

type umhState struct {
	sync.RWMutex
	routes   map[string]routePolicy
	messages map[string]messageRequest
}

func newUMHState() *umhState {
	return &umhState{routes: map[string]routePolicy{}, messages: map[string]messageRequest{}}
}

func (s *umhState) listRoutes() []routePolicy {
	s.RLock()
	defer s.RUnlock()
	res := make([]routePolicy, 0, len(s.routes))
	for _, r := range s.routes {
		res = append(res, r)
	}
	return res
}

func (s *umhState) putRoute(policy routePolicy) {
	s.Lock()
	defer s.Unlock()
	s.routes[policy.ID] = policy
}

func (s *umhState) addMessage(msg messageRequest) {
	s.Lock()
	defer s.Unlock()
	s.messages[msg.ID] = msg
}

func main() {
	cfg, err := config.FromEnv("UMH_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	secret := os.Getenv("UMH_JWT_SECRET")
	authValidator := auth.Validator{Issuer: cfg.JWTIssuer, Audiences: cfg.AllowedAudiences, Secret: []byte(secret)}

	state := newUMHState()
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.messaging", cfg.ServiceName)
	defer producer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	mux.Handle("/api/v1/routes", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, state.listRoutes())
		case http.MethodPost:
			var payload routePolicy
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if payload.ID == "" {
				payload.ID = generateID()
			}
			state.putRoute(payload)
			respondWithStatus(w, payload, http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	})))

	mux.Handle("/api/v1/messages", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			TenantID    string                 `json:"tenantId"`
			Channel     string                 `json:"channel"`
			Destination string                 `json:"destination"`
			Payload     map[string]interface{} `json:"payload"`
			Metadata    map[string]interface{} `json:"metadata"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		msg := messageRequest{
			ID:          generateID(),
			TenantID:    payload.TenantID,
			Channel:     payload.Channel,
			Destination: payload.Destination,
			Payload:     payload.Payload,
			Metadata:    payload.Metadata,
			Status:      "accepted",
			AcceptedAt:  time.Now().UTC(),
		}
		state.addMessage(msg)
		_ = producer.Publish(r.Context(), []byte(msg.TenantID), mustJSON(msg))
		respondWithStatus(w, map[string]string{"id": msg.ID, "status": msg.Status}, http.StatusAccepted)
	})))

	tlsConfig := loadTLSConfig(cfg)
	httpServer := server.NewHTTPServer(mux, addrFromPort(cfg.HTTPPort), tlsConfig)
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc init", "error", err)
		return
	}

	grpcSvc := &messagingService{state: state, producer: producer}
	grpcServer.Server.RegisterService(&messagingServiceDesc, grpcSvc)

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

type messagingService struct {
	state    *umhState
	producer *messaging.Producer
}

func (m *messagingService) SubmitMessage(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	tenant := payload.GetFields()["tenantId"].GetStringValue()
	channel := payload.GetFields()["channel"].GetStringValue()
	destination := payload.GetFields()["destination"].GetStringValue()
	msg := messageRequest{
		ID:          generateID(),
		TenantID:    tenant,
		Channel:     channel,
		Destination: destination,
		Payload:     map[string]interface{}{"body": payload.GetFields()["payload"]},
		Status:      "accepted",
		AcceptedAt:  time.Now().UTC(),
	}
	m.state.addMessage(msg)
	_ = m.producer.Publish(ctx, []byte(tenant), mustJSON(msg))
	return structpb.NewStruct(map[string]interface{}{"id": msg.ID, "status": msg.Status})
}

func (m *messagingService) ListRoutes(ctx context.Context, _ *structpb.Struct) (*structpb.Struct, error) {
	routes := m.state.listRoutes()
	data := make([]interface{}, 0, len(routes))
	for _, r := range routes {
		data = append(data, map[string]interface{}{
			"id":       r.ID,
			"name":     r.Name,
			"priority": r.Priority,
			"criteria": r.Criteria,
			"actions":  r.Actions,
		})
	}
	return structpb.NewStruct(map[string]interface{}{"routes": data})
}

var messagingServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.umh.v1.MessagingService",
	HandlerType: (*messagingService)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SubmitMessage",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*messagingService).SubmitMessage(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.umh.v1.MessagingService/SubmitMessage"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*messagingService).SubmitMessage(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
		{
			MethodName: "ListRoutes",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*messagingService).ListRoutes(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.umh.v1.MessagingService/ListRoutes"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*messagingService).ListRoutes(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
}
