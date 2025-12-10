package main

import (
	"context"
	"crypto/tls"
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
	"github.com/project-catalyst/pkg/database/mongodb"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
	"go.mongodb.org/mongo-driver/bson"
)

type auditRecord struct {
	ID        string    `json:"id" bson:"_id"`
	TenantID  string    `json:"tenantId" bson:"tenant_id"`
	Actor     string    `json:"actor" bson:"actor"`
	Action    string    `json:"action" bson:"action"`
	CreatedAt time.Time `json:"createdAt" bson:"created_at"`
}

type template struct {
	Code         string   `json:"code" bson:"code"`
	Name         string   `json:"name" bson:"name"`
	Jurisdiction string   `json:"jurisdiction" bson:"jurisdiction"`
	Controls     []string `json:"controls" bson:"controls"`
}

type complianceState struct {
	client *mongodb.Client
}

func newComplianceState(client *mongodb.Client) *complianceState {
	// Seed templates if needed
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := client.Collection("templates")
	count, _ := coll.CountDocuments(ctx, bson.M{})
	if count == 0 {
		templates := []interface{}{
			template{Code: "gdpr", Name: "GDPR", Jurisdiction: "EU", Controls: []string{"Data minimization", "Right to erasure"}},
			template{Code: "tcpa", Name: "TCPA", Jurisdiction: "US", Controls: []string{"Consent tracking", "Opt-out workflows"}},
		}
		_, _ = coll.InsertMany(ctx, templates)
	}

	return &complianceState{client: client}
}

func (s *complianceState) addAudit(record auditRecord) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("audits")
	_, err := coll.InsertOne(ctx, record)
	if err != nil {
		logging.NewLogger("compliance-service").Error("failed to add audit", "error", err)
	}
}

func (s *complianceState) searchAudits(tenant, actor string) []auditRecord {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if tenant != "" {
		filter["tenant_id"] = tenant
	}
	if actor != "" {
		filter["actor"] = actor
	}

	coll := s.client.Collection("audits")
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		logging.NewLogger("compliance-service").Error("failed to search audits", "error", err)
		return []auditRecord{}
	}
	defer cursor.Close(ctx)

	var results []auditRecord
	if err := cursor.All(ctx, &results); err != nil {
		logging.NewLogger("compliance-service").Error("failed to decode audits", "error", err)
		return []auditRecord{}
	}
	return results
}

func (s *complianceState) listTemplates() []template {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("templates")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("compliance-service").Error("failed to list templates", "error", err)
		return []template{}
	}
	defer cursor.Close(ctx)

	var results []template
	if err := cursor.All(ctx, &results); err != nil {
		logging.NewLogger("compliance-service").Error("failed to decode templates", "error", err)
		return []template{}
	}
	return results
}

type Policy struct {
	ID          string    `json:"id" bson:"_id"`
	Name        string    `json:"name" bson:"name"`
	Description string    `json:"description" bson:"description"`
	Status      string    `json:"status" bson:"status"` // active, inactive
	Rules       []string  `json:"rules" bson:"rules"`
	CreatedAt   time.Time `json:"createdAt" bson:"created_at"`
}

func (s *complianceState) listPolicies() []Policy {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("policies")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		logging.NewLogger("compliance-service").Error("failed to list policies", "error", err)
		return []Policy{}
	}
	defer cursor.Close(ctx)

	var results []Policy
	if err := cursor.All(ctx, &results); err != nil {
		logging.NewLogger("compliance-service").Error("failed to decode policies", "error", err)
		return []Policy{}
	}
	return results
}

func (s *complianceState) createPolicy(p Policy) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("policies")
	_, err := coll.InsertOne(ctx, p)
	return err
}

func (s *complianceState) updatePolicy(id string, p Policy) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("policies")
	filter := bson.M{"_id": id}
	update := bson.M{"$set": p}
	_, err := coll.UpdateOne(ctx, filter, update)
	return err
}

func (s *complianceState) deletePolicy(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := s.client.Collection("policies")
	_, err := coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func main() {
	cfg, err := config.FromEnv("COMPLIANCE_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)
	secret := os.Getenv("COMPLIANCE_JWT_SECRET")
	authValidator := auth.Validator{Issuer: cfg.JWTIssuer, Audiences: cfg.AllowedAudiences, Secret: []byte(secret)}

	mongoClient, err := mongodb.NewClient(context.Background(), mongodb.Config{
		URI:      cfg.DBaaSMongoDBURI,
		Database: "compliance_service",
	})
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		panic(err)
	}
	defer mongoClient.Close(context.Background())

	state := newComplianceState(mongoClient)
	producer := messaging.NewProducer(cfg.KafkaBrokers, "vas.compliance.audit", cfg.ServiceName)
	defer producer.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	mux.Handle("/api/v1/audits", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			tenant := r.URL.Query().Get("tenantId")
			actor := r.URL.Query().Get("actor")
			respondJSON(w, state.searchAudits(tenant, actor))
		case http.MethodPost:
			var payload auditRecord
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if payload.ID == "" {
				payload.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
			}
			payload.CreatedAt = time.Now().UTC()
			state.addAudit(payload)
			_ = producer.Publish(r.Context(), []byte(payload.TenantID), mustJSON(payload))
			respondWithStatus(w, payload, http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	})))

	mux.Handle("/api/v1/compliance-templates", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		respondJSON(w, state.listTemplates())
	})))

	mux.Handle("/api/v1/policies", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			respondJSON(w, state.listPolicies())
		case http.MethodPost:
			var p Policy
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if p.ID == "" {
				p.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
			}
			p.CreatedAt = time.Now().UTC()
			if err := state.createPolicy(p); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondWithStatus(w, p, http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	})))

	mux.Handle("/api/v1/policies/", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/api/v1/policies/"):]
		switch r.Method {
		case http.MethodPut:
			var p Policy
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if err := state.updatePolicy(id, p); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondJSON(w, map[string]bool{"success": true})
		case http.MethodDelete:
			if err := state.deletePolicy(id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			respondJSON(w, map[string]bool{"success": true})
		default:
			http.NotFound(w, r)
		}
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

	grpcSvc := &auditService{state: state, producer: producer}
	grpcServer.Server.RegisterService(&auditServiceDesc, grpcSvc)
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

func mustJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

type auditService struct {
	state    *complianceState
	producer *messaging.Producer
}

func (a *auditService) SearchAudits(ctx context.Context, payload *structpb.Struct) (*structpb.Struct, error) {
	tenant := payload.GetFields()["tenantId"].GetStringValue()
	actor := payload.GetFields()["actor"].GetStringValue()
	records := a.state.searchAudits(tenant, actor)
	data := make([]interface{}, 0, len(records))
	for _, record := range records {
		data = append(data, map[string]interface{}{
			"id":        record.ID,
			"tenantId":  record.TenantID,
			"actor":     record.Actor,
			"action":    record.Action,
			"createdAt": record.CreatedAt.Format(time.RFC3339),
		})
	}
	return structpb.NewStruct(map[string]interface{}{"audits": data})
}

type AuditService interface {
	SearchAudits(context.Context, *structpb.Struct) (*structpb.Struct, error)
}

var auditServiceDesc = grpc.ServiceDesc{
	ServiceName: "vas.compliance.v1.AuditService",
	HandlerType: (*AuditService)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SearchAudits",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(structpb.Struct)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(AuditService).SearchAudits(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/vas.compliance.v1.AuditService/SearchAudits"}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(AuditService).SearchAudits(ctx, req.(*structpb.Struct))
				}
				return interceptor(ctx, in, info, handler)
			},
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "compliance_service.proto",
}
