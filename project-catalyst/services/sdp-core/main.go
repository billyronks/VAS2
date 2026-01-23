package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/project-catalyst/pkg/auth"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/database/mongodb"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type tenant struct {
	ID        string    `json:"id" bson:"_id"`
	Name      string    `json:"name" bson:"name"`
	Region    string    `json:"region" bson:"region"`
	Status    string    `json:"status" bson:"status"`
	CreatedAt time.Time `json:"createdAt" bson:"created_at"`
	Sandbox   bool      `json:"sandboxEnabled" bson:"sandbox_enabled"`
}

type workflow struct {
	Name    string                 `json:"name" bson:"name"`
	Version string                 `json:"version" bson:"version"`
	Graph   map[string]interface{} `json:"graph" bson:"graph"`
}

type Operator struct {
	ID          string       `json:"id" bson:"_id"`
	Name        string       `json:"name" bson:"name"`
	MCC         string       `json:"mcc" bson:"mcc"`
	MNC         string       `json:"mnc" bson:"mnc"`
	Country     string       `json:"country" bson:"country"`
	Status      string       `json:"status" bson:"status"`
	Connections []Connection `json:"connections" bson:"connections"`
	CreatedAt   time.Time    `json:"createdAt" bson:"created_at"`
	UpdatedAt   time.Time    `json:"updatedAt" bson:"updated_at"`
}

type Connection struct {
	ID         string      `json:"id" bson:"id"`
	Name       string      `json:"name" bson:"name"`         // e.g. "Transactional", "USSD"
	Protocol   string      `json:"protocol" bson:"protocol"` // "SMPP" or "HTTP"
	Status     string      `json:"status" bson:"status"`     // "active" / "inactive"
	SMPPConfig *SMPPConfig `json:"smppConfig,omitempty" bson:"smpp_config,omitempty"`
	HTTPConfig *HTTPConfig `json:"httpConfig,omitempty" bson:"http_config,omitempty"`
}

type HTTPConfig struct {
	URL     string            `json:"url" bson:"url"`
	Headers map[string]string `json:"headers" bson:"headers"`
}

type SMPPConfig struct {
	Addr       string `json:"addr" bson:"addr"` // host:port
	SystemID   string `json:"systemId" bson:"system_id"`
	Password   string `json:"password" bson:"password"`
	SystemType string `json:"systemType" bson:"system_type"`
	BindMode   string `json:"bindMode" bson:"bind_mode"` // "transceiver", "transmitter", "receiver"
}

type ConnectionStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`   // HTTP / SMPP
	Status    string `json:"status"` // UP / DOWN / CONNECTING
	Details   string `json:"details"`
	LastSeen  string `json:"lastSeen"`
}

type state struct {
	client *mongodb.Client
}

type Service struct {
	ServiceCode string   `json:"serviceCode" bson:"service_code"`
	Name        string   `json:"name" bson:"name"`
	Description string   `json:"description" bson:"description"`
	Status      string   `json:"status" bson:"status"`
	Provider    string   `json:"provider" bson:"provider"`
	Telcos      []string `json:"telcos" bson:"telcos"`
	FlowID      string   `json:"flowId" bson:"flow_id"`
	Type        string   `json:"type" bson:"type"`           // "visual" or "remote"
	TargetURL   string   `json:"targetUrl" bson:"target_url"` // Webhook URL (if remote)
}

func newState(client *mongodb.Client) *state {
	return &state{client: client}
}

func (s *state) listServices() []Service {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("services")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("sdp-core").Error("failed to list services", "error", err)
		return []Service{}
	}
	defer cursor.Close(ctx)

	var services []Service
	if err := cursor.All(ctx, &services); err != nil {
		logging.NewLogger("sdp-core").Error("failed to decode services", "error", err)
		return []Service{}
	}
	return services
}

func (s *state) listTenants() []tenant {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("tenants")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("sdp-core").Error("failed to list tenants", "error", err)
		return []tenant{}
	}
	defer cursor.Close(ctx)

	var tenants []tenant
	if err := cursor.All(ctx, &tenants); err != nil {
		logging.NewLogger("sdp-core").Error("failed to decode tenants", "error", err)
		return []tenant{}
	}
	return tenants
}

func (s *state) addTenant(t tenant) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("tenants")
	_, err := coll.InsertOne(ctx, t)
	if err != nil {
		logging.NewLogger("sdp-core").Error("failed to add tenant", "error", err)
	}
}

func (s *state) addWorkflow(id string, wf workflow) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Verify tenant exists
	collTenants := s.client.Collection("tenants")
	if err := collTenants.FindOne(ctx, bson.M{"_id": id}).Err(); err != nil {
		return errors.New("tenant not found")
	}

	collWorkflows := s.client.Collection("workflows")
	// Store workflow with tenant ID
	wfDoc := bson.M{
		"tenant_id": id,
		"name":      wf.Name,
		"version":   wf.Version,
		"graph":     wf.Graph,
	}
	_, err := collWorkflows.InsertOne(ctx, wfDoc)
	return err
}

func (s *state) listOperators() []Operator {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("operators")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("sdp-core").Error("failed to list operators", "error", err)
		return []Operator{}
	}
	defer cursor.Close(ctx)

	var ops []Operator
	if err := cursor.All(ctx, &ops); err != nil {
		logging.NewLogger("sdp-core").Error("failed to decode operators", "error", err)
		return []Operator{}
	}
	return ops
}

func (s *state) saveOperator(op Operator) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("operators")
	opts := options.Update().SetUpsert(true)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": op.ID}, bson.M{"$set": op}, opts)
	return err
}

func (s *state) saveService(svc Service, producer *messaging.Producer) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("services")
	opts := options.Update().SetUpsert(true)
	// Upsert by ServiceCode (Shortcode)
	_, err := coll.UpdateOne(ctx, bson.M{"service_code": svc.ServiceCode}, bson.M{"$set": svc}, opts)
	if err != nil {
		return err
	}

	// Publish Event
	// Topic: vas.events.services
	// Key: ServiceCode
	eventData, _ := json.Marshal(svc)
	if err := producer.Publish(context.Background(), []byte(svc.ServiceCode), eventData); err != nil {
		// Log but don't fail the save
		logging.NewLogger("sdp-core").Error("failed to publish service event", "error", err, "code", svc.ServiceCode)
	}
	return nil
}

func main() {
	fmt.Println("Starting SDP Core...")
	cfg, err := config.FromEnv("SDP_")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Config loaded successfully")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	logger.Info("initializing sdp core", "config", cfg)

	secret := os.Getenv("SDP_JWT_SECRET")
	if secret == "" {
		logger.Warn("SDP_JWT_SECRET is empty, using default for dev")
		secret = "default-secret-for-dev"
	}

	authValidator := auth.Validator{
		Issuer:    cfg.JWTIssuer,
		Audiences: cfg.AllowedAudiences,
		Secret:    []byte(secret),
	}

	fmt.Println("Connecting to MongoDB...")
	mongoClient, err := mongodb.NewClient(context.Background(), mongodb.Config{
		URI:      cfg.DBaaSMongoDBURI,
		Database: "sdp_core",
	})
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		fmt.Printf("Failed to connect to MongoDB: %v\n", err)
		os.Exit(1)
	}
	defer mongoClient.Close(context.Background())
	fmt.Println("Connected to MongoDB")

	state := newState(mongoClient)
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.orchestration", cfg.ServiceName)
	defer producer.Close()

	serviceEventProducer := messaging.NewProducer(cfg.KafkaBrokers, "vas.events.services", cfg.ServiceName)
	defer serviceEventProducer.Close()

	// Initialize Redis for state lookups
	redisCfg := dragonfly.Config{
		Addrs:      cfg.DBaaSRedisAddrs,
		KeyPrefix:  "vas", // Check if this matches writer prefix
		DefaultTTL: 24 * time.Hour,
	}
	if len(redisCfg.Addrs) == 0 {
		redisCfg.Addrs = []string{"dragonfly:6379"}
	}
	redisClient, err := dragonfly.NewClient(redisCfg)
	if err != nil {
		logger.Error("failed to connect to redis", "error", err)
		// Proceed without Redis, but status will be stale
	}
	// No defer Close() here as we use it until shutdown? Or main exits.
	// Typically we defer Close() but let's make sure it's closed on stop.
	if redisClient != nil {
		defer redisClient.Close()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/api/v1/tenants", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, map[string]interface{}{"tenants": state.listTenants()})
		case http.MethodPost:
			var payload struct {
				Name           string `json:"name"`
				Region         string `json:"region"`
				SandboxEnabled bool   `json:"sandboxEnabled"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			id := uuid.NewString()
			tenant := tenant{
				ID:        id,
				Name:      payload.Name,
				Region:    payload.Region,
				Sandbox:   payload.SandboxEnabled,
				Status:    "active",
				CreatedAt: time.Now().UTC(),
			}
			state.addTenant(tenant)
			_ = producer.Publish(r.Context(), []byte("tenant"), []byte(id))
			respondWithStatus(w, tenant, http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	})))

	var workflowsHandler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		parts := splitPath(r.URL.Path)
		if len(parts) != 4 || parts[3] != "workflows" {
			http.NotFound(w, r)
			return
		}
		tenantID := parts[2]
		var wf workflow
		if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		if wf.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		if err := state.addWorkflow(tenantID, wf); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		respondWithStatus(w, map[string]string{"status": "accepted"}, http.StatusAccepted)
	})

	mux.Handle("/api/v1/tenants/", authValidator.Middleware(workflowsHandler))

	mux.Handle("/api/v1/services", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			respondJSON(w, map[string]interface{}{"services": state.listServices()})
			return
		}
		if r.Method == http.MethodPost {
			var svc Service
			if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if svc.ServiceCode == "" || svc.Name == "" {
				http.Error(w, "code and name required", http.StatusBadRequest)
				return
			}
			
			// Default fields
			if svc.Status == "" {
				svc.Status = "active"
			}
			if svc.FlowID == "" && svc.Type != "remote" {
				// Warn but allow (maybe external routing?)
				logger.Warn("service created without flowID", "code", svc.ServiceCode)
			}
			if svc.Type == "remote" && svc.TargetURL == "" {
				http.Error(w, "targetUrl required for remote services", http.StatusBadRequest)
				return
			}

			if err := state.saveService(svc, serviceEventProducer); err != nil {
				logging.NewLogger("sdp-core").Error("failed to save service", "error", err)
				http.Error(w, "failed to save", http.StatusInternalServerError)
				return
			}
			respondWithStatus(w, svc, http.StatusCreated)
			return
		}
		http.NotFound(w, r)
	}))

	// OPERATORS API
	mux.Handle("/api/v1/operators", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			respondJSON(w, state.listOperators())
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			var op Operator
			if err := json.NewDecoder(r.Body).Decode(&op); err != nil {
				logger.Error("operators api decode failed", "error", err)
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			// Validation
			if op.Name == "" || op.MCC == "" {
				logger.Warn("operators api validation failed", "name", op.Name, "mcc", op.MCC)
				http.Error(w, "name and mcc required", http.StatusBadRequest)
				return
			}
			
			if op.ID == "" {
				op.ID = uuid.NewString()
				op.CreatedAt = time.Now().UTC()
			} else {
				// Keep createdAt if updating
				op.UpdatedAt = time.Now().UTC()
			}

			// Ensure Connections have IDs
			for i := range op.Connections {
				if op.Connections[i].ID == "" {
					op.Connections[i].ID = uuid.NewString()
				}
				if op.Connections[i].Status == "" {
					op.Connections[i].Status = "active" // Default
				}
			}

			if err := state.saveOperator(op); err != nil {
				logger.Error("operators api save failed", "error", err)
				http.Error(w, "failed to save operator", http.StatusInternalServerError)
				return
			}
			logger.Info("operator saved successfully", "id", op.ID, "name", op.Name)
			respondWithStatus(w, op, http.StatusCreated)
			return
		}
		http.NotFound(w, r)
	}))

	// CONNECTIONS API (For Binds Page)
	mux.Handle("/api/v1/connections", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		
		// 1. Get Operators
		ops := state.listOperators()
		var connections []ConnectionStatus

		for _, op := range ops {
			for _, conn := range op.Connections {
				status := "UP" // Default for HTTP
				details := "Endpoint Configured"

				if conn.Protocol == "SMPP" {
					// Query Redis for getway status
					status = "DOWN"
					details = "Waiting for SMPP Gateway"

					if redisClient != nil {
						var val map[string]string
						// Key: smpp:status:<ConnectionID>
						if err := redisClient.Get(r.Context(), "vas", "smpp:status:"+conn.ID, &val); err == nil {
							if v, ok := val["status"]; ok {
								status = v
							}
							if v, ok := val["details"]; ok {
								details = v
							}
						}
					}
				}

				if conn.Protocol == "" {
					conn.Protocol = "HTTP"
				}

				connections = append(connections, ConnectionStatus{
					ID:       conn.ID,
					Name:     fmt.Sprintf("%s - %s", op.Name, conn.Name),
					Type:     conn.Protocol,
					Status:   status,
					Details:  details,
					LastSeen: time.Now().UTC().Format(time.RFC3339),
				})
			}
		}
		
		respondJSON(w, connections)
	}))

	// Token Generation Endpoint (Unauthenticated for Dev/Dashboard usage)
	mux.HandleFunc("/api/v1/tokens", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			TenantID string   `json:"tenantId"`
			Scopes   []string `json:"scopes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		
		// Default values if missing
		if payload.TenantID == "" {
			payload.TenantID = "default-tenant"
		}
		if len(payload.Scopes) == 0 {
			payload.Scopes = []string{"admin"}
		}

		// Create Token
		claims := auth.Claims{
			TenantID: payload.TenantID,
			Scopes:   payload.Scopes,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				Issuer:    cfg.JWTIssuer,
				Audience:  cfg.AllowedAudiences,
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := token.SignedString([]byte(secret))
		if err != nil {
			http.Error(w, "failed to sign token", http.StatusInternalServerError)
			return
		}
		
		// Determine if running in production (HTTPS required for Secure flag)
		isProduction := os.Getenv("NODE_ENV") == "production"
		
		// Set HTTP-only cookie (secure authentication)
		http.SetCookie(w, &http.Cookie{
			Name:     "auth_token",
			Value:    signedToken,
			Path:     "/",
			MaxAge:   86400, // 24 hours
			HttpOnly: true,  // Not accessible via JavaScript (XSS protection)
			Secure:   isProduction, // HTTPS only in production
			SameSite: http.SameSiteStrictMode, // CSRF protection
		})
		
		// Return success message (no token in response body)
		respondJSON(w, map[string]string{
			"message": "Authentication successful",
			"tenantId": payload.TenantID,
		})
	})

	tlsConfig := loadTLSConfig(cfg)
	// Wrap mux with CORS middleware
	handler := enableCORS(mux)
	httpServer := server.NewHTTPServer(handler, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})

	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("failed to init grpc server", "error", err)
		return
	}
	orchSvc := &orchestrationService{state: state}
	grpcServer.Server.RegisterService(&orchestrationServiceDesc, orchSvc)

	metrics := observability.NewMetricsServer()

	group := &sync.WaitGroup{}
	group.Add(3)
	go func() {
		defer group.Done()
		if err := httpServer.Start(ctx, logger); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
		}
	}()

	go func() {
		defer group.Done()
		if err := grpcServer.Start(ctx, logger); err != nil {
			logger.Error("grpc server error", "error", err)
		}
	}()

	go func() {
		defer group.Done()
		metricsAddr := addrFromPort(cfg.MetricsPort)
		logger.Info("metrics server listening", "addr", metricsAddr)
		if err := metrics.Serve(ctx, metricsAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics server error", "error", err)
		}
	}()

	group.Wait()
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

func addrFromPort(port int) string {
	return ":" + strconv.Itoa(port)
}

func respondJSON(w http.ResponseWriter, payload interface{}) {
	respondWithStatus(w, payload, http.StatusOK)
}

func respondWithStatus(w http.ResponseWriter, payload interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func splitPath(path string) []string {
	parts := []string{}
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				parts = append(parts, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		parts = append(parts, path[start:])
	}
	return parts
}

type orchestrationService struct {
	state *state
}

func (s *orchestrationService) ListTenants(ctx context.Context, _ *emptypb.Empty) (*structpb.Struct, error) {
	tenants := s.state.listTenants()
	data := make([]interface{}, 0, len(tenants))
	for _, t := range tenants {
		data = append(data, map[string]interface{}{
			"id":        t.ID,
			"name":      t.Name,
			"region":    t.Region,
			"status":    t.Status,
			"sandbox":   t.Sandbox,
			"createdAt": t.CreatedAt.Format(time.RFC3339),
		})
	}
	return structpb.NewStruct(map[string]interface{}{"tenants": data})
}

func (s *orchestrationService) DeployWorkflow(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	name := payload.GetFields()["name"].GetStringValue()
	version := payload.GetFields()["version"].GetStringValue()
	tenantID := payload.GetFields()["tenantId"].GetStringValue()
	wf := workflow{Name: name, Version: version, Graph: map[string]interface{}{"definition": payload.AsMap()}}
	if err := s.state.addWorkflow(tenantID, wf); err != nil {
		return nil, err
	}
	return structpb.NewStruct(map[string]interface{}{"status": "accepted"})
}

type OrchestrationServiceServer interface {
	ListTenants(context.Context, *emptypb.Empty) (*structpb.Struct, error)
	DeployWorkflow(context.Context, *structpb.Struct) (*structpb.Struct, error)
}

var orchestrationServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.sdp.v1.OrchestrationService",
	HandlerType: (*OrchestrationServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListTenants",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*orchestrationService).ListTenants(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.sdp.v1.OrchestrationService/ListTenants"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*orchestrationService).ListTenants(ctx, req.(*emptypb.Empty))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
		{
			MethodName: "DeployWorkflow",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(*orchestrationService).DeployWorkflow(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.sdp.v1.OrchestrationService/DeployWorkflow"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(*orchestrationService).DeployWorkflow(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "orchestration.proto",
}
