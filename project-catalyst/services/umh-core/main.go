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
	"sync/atomic"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/project-catalyst/pkg/auth"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/mongodb"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type routePolicy struct {
	ID       string                 `json:"id" bson:"_id"`
	Name     string                 `json:"name" bson:"name"`
	Priority int                    `json:"priority" bson:"priority"`
	Criteria map[string]interface{} `json:"criteria" bson:"criteria"`
	Actions  map[string]interface{} `json:"actions" bson:"actions"`
}

type messageRequest struct {
	ID          string                 `json:"id" bson:"_id"`
	TenantID    string                 `json:"tenantId" bson:"tenant_id"`
	Channel     string                 `json:"channel" bson:"channel"`
	Destination string                 `json:"destination" bson:"destination"`
	Payload     map[string]interface{} `json:"payload" bson:"payload"`
	Metadata    map[string]interface{} `json:"metadata" bson:"metadata"`
	Status      string                 `json:"status" bson:"status"`
	AcceptedAt  time.Time              `json:"acceptedAt" bson:"accepted_at"`
}

type umhState struct {
	client           *mongodb.Client
	messagingCounter uint64
	voiceCounter     uint64
	messagingTPS     uint64
	voiceCPS         uint64
}

func newUMHState(client *mongodb.Client) *umhState {
	s := &umhState{client: client}
	go s.startStatsWorker()
	return s
}

func (s *umhState) startStatsWorker() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		// Snapshot current counters and reset them
		msgs := atomic.SwapUint64(&s.messagingCounter, 0)
		voices := atomic.SwapUint64(&s.voiceCounter, 0)

		// Store as the "last second" rate
		atomic.StoreUint64(&s.messagingTPS, msgs)
		atomic.StoreUint64(&s.voiceCPS, voices)
	}
}

func (s *umhState) listRoutes() []routePolicy {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("routes")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("umh-core").Error("failed to list routes", "error", err)
		return []routePolicy{}
	}
	defer cursor.Close(ctx)

	routes := []routePolicy{}
	if err := cursor.All(ctx, &routes); err != nil {
		logging.NewLogger("umh-core").Error("failed to decode routes", "error", err)
		return []routePolicy{}
	}
	return routes
}

func (s *umhState) putRoute(policy routePolicy) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("routes")
	opts := options.Update().SetUpsert(true)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": policy.ID}, bson.M{"$set": policy}, opts)
	if err != nil {
		logging.NewLogger("umh-core").Error("failed to put route", "error", err)
	}
}

func (s *umhState) addMessage(msg messageRequest) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("messages")
	_, err := coll.InsertOne(ctx, msg)
	if err != nil {
		logging.NewLogger("umh-core").Error("failed to add message", "error", err)
	}

	// Update stats
	atomic.AddUint64(&s.messagingCounter, 1)
	if strings.EqualFold(msg.Channel, "voice") {
		atomic.AddUint64(&s.voiceCounter, 1)
	}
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
	
	// Check if auth is disabled for testing/development
	disableAuth := os.Getenv("UMH_DISABLE_AUTH") == "true"
	if disableAuth {
		logger.Info("authentication disabled for testing/development")
	}

	mongoClient, err := mongodb.NewClient(context.Background(), mongodb.Config{
		URI:      cfg.DBaaSMongoDBURI,
		Database: "umh_core",
	})
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		panic(err)
	}
	defer mongoClient.Close(context.Background())

	state := newUMHState(mongoClient)
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.messaging", cfg.ServiceName)
	defer producer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	routesHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})
	mux.Handle("/api/v1/routes", conditionalAuth(disableAuth, authValidator, routesHandler))

	messagesHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})
	mux.Handle("/api/v1/messages", conditionalAuth(disableAuth, authValidator, messagesHandler))

	mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		stats := map[string]uint64{
			"messaging_tps": atomic.LoadUint64(&state.messagingTPS),
			"voice_cps":     atomic.LoadUint64(&state.voiceCPS),
		}
		respondJSON(w, stats)
	})

	tlsConfig := loadTLSConfig(cfg)
	// Wrap mux with CORS middleware
	handler := enableCORS(mux)
	httpServer := server.NewHTTPServer(handler, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc init", "error", err)
		return
	}

	if grpcServer != nil && grpcServer.Server != nil {
		grpcSvc := &messagingService{state: state, producer: producer}
		grpcServer.Server.RegisterService(&messagingServiceDesc, grpcSvc)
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

// conditionalAuth applies auth middleware only if auth is enabled
func conditionalAuth(disableAuth bool, validator auth.Validator, handler http.Handler) http.Handler {
	if disableAuth {
		return handler
	}
	return validator.Middleware(handler)
}

type MessagingServiceServer interface {
	SubmitMessage(context.Context, *structpb.Struct) (*structpb.Struct, error)
	ListRoutes(context.Context, *structpb.Struct) (*structpb.Struct, error)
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
	HandlerType: (*MessagingServiceServer)(nil),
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
