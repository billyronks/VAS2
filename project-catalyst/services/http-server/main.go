package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var version = "1.0.0"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting http-server", "version", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configuration
	kafkaBrokers := getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"})
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	httpPort := getEnv("HTTP_PORT", "8092")

	// MongoDB
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		os.Exit(1)
	}
	defer mongoClient.Disconnect(ctx)

	db := mongoClient.Database("smsc")
	providersCol := db.Collection("service_providers")
	gatewaysCol := db.Collection("gateways")

	// Kafka producers
	preMessageProducer := messaging.NewProducer(kafkaBrokers, messaging.PreMessageTopic, "http-server-message")
	defer preMessageProducer.Close()

	cdrProducer := messaging.NewProducer(kafkaBrokers, messaging.CDRTopic, "http-server-cdr")
	defer cdrProducer.Close()

	// HTTP Server
	mux := http.NewServeMux()

	// Message API (per PAiCore)
	mux.HandleFunc("POST /message", func(w http.ResponseWriter, r *http.Request) {
		handleSendMessage(w, r, logger, preMessageProducer, providersCol)
	})

	// Service Provider CRUD
	mux.HandleFunc("GET /api/v1/service-providers", func(w http.ResponseWriter, r *http.Request) {
		handleListProviders(w, r, providersCol)
	})
	mux.HandleFunc("POST /api/v1/service-providers", func(w http.ResponseWriter, r *http.Request) {
		handleCreateProvider(w, r, logger, providersCol)
	})
	mux.HandleFunc("PUT /api/v1/service-providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		handleUpdateProvider(w, r, logger, providersCol)
	})
	mux.HandleFunc("DELETE /api/v1/service-providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		handleDeleteProvider(w, r, logger, providersCol)
	})

	// Gateway/MNO CRUD
	mux.HandleFunc("GET /api/v1/gateways", func(w http.ResponseWriter, r *http.Request) {
		handleListGateways(w, r, gatewaysCol)
	})
	mux.HandleFunc("POST /api/v1/gateways", func(w http.ResponseWriter, r *http.Request) {
		handleCreateGateway(w, r, logger, gatewaysCol)
	})

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Start DLR consumer (delivers callbacks)
	go runDLRConsumer(ctx, logger, kafkaBrokers, providersCol)

	server := &http.Server{
		Addr:    ":" + httpPort,
		Handler: mux,
	}

	go func() {
		logger.Info("http server listening", "port", httpPort)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()

	// Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down http-server")
	server.Shutdown(ctx)
	cancel()
}

// SendMessageRequest per PAiCore HTTP Server API
type SendMessageRequest struct {
	SystemID          string   `json:"system_id"`
	SourceAddr        string   `json:"source_addr"`
	SourceAddrTON     int      `json:"source_addr_ton"`
	SourceAddrNPI     int      `json:"source_addr_npi"`
	DestinationAddr   any      `json:"destination_addr"` // string or []string
	DestAddrTON       int      `json:"dest_addr_ton"`
	DestAddrNPI       int      `json:"dest_addr_npi"`
	RegisteredDelivery int     `json:"registered_delivery"`
	DataCoding        int      `json:"data_coding"`
	ShortMessage      string   `json:"short_message"`
	ProtocolID        int      `json:"protocol_id"` // 64 for Silent SMS
	CustomParams      map[string]string `json:"custom_parameters,omitempty"`
}

type SendMessageResponse struct {
	SystemID     string   `json:"system_id"`
	MessageID    any      `json:"message_id"` // string or []string
	ErrorMessage string   `json:"error_message"`
}

func handleSendMessage(w http.ResponseWriter, r *http.Request, logger *slog.Logger, 
	producer *messaging.Producer, providersCol *mongo.Collection) {

	body, _ := io.ReadAll(r.Body)
	var req SendMessageRequest
	if err := json.Unmarshal(body, &req); err != nil {
		respondError(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Validate system_id against providers
	ctx := r.Context()
	var provider models.ServiceProvider
	err := providersCol.FindOne(ctx, bson.M{"system_id": req.SystemID}).Decode(&provider)
	if err != nil {
		respondError(w, "invalid system_id", http.StatusUnauthorized)
		return
	}

	// Parse destinations (single or multiple)
	var destinations []string
	switch dest := req.DestinationAddr.(type) {
	case string:
		destinations = []string{dest}
	case []interface{}:
		for _, d := range dest {
			if s, ok := d.(string); ok {
				destinations = append(destinations, s)
			}
		}
	}

	if len(destinations) == 0 {
		respondError(w, "destination_addr required", http.StatusBadRequest)
		return
	}

	// Generate message IDs and publish to pre.message
	var messageIDs []string
	for _, dest := range destinations {
		messageID := fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().UnixMicro()%1000000)
		messageIDs = append(messageIDs, messageID)

		event := &models.MessageEvent{
			ID:                 messageID,
			MessageID:          messageID,
			SystemID:           req.SystemID,
			SourceAddr:         req.SourceAddr,
			SourceAddrTON:      defaultInt(req.SourceAddrTON, 1),
			SourceAddrNPI:      defaultInt(req.SourceAddrNPI, 1),
			DestAddr:           dest,
			DestAddrTON:        defaultInt(req.DestAddrTON, 1),
			DestAddrNPI:        defaultInt(req.DestAddrNPI, 1),
			ShortMessage:       req.ShortMessage,
			DataCoding:         req.DataCoding,
			RegisteredDelivery: req.RegisteredDelivery,
			ProtocolID:         req.ProtocolID,
			OriginProtocol:     "HTTP",
			OriginNetworkType:  "SP",
			CreatedAt:          time.Now(),
			ReceiveTime:        time.Now().UnixMilli(),
		}

		eventData, _ := json.Marshal(event)
		if err := producer.Publish(ctx, []byte(messageID), eventData); err != nil {
			logger.Error("failed to publish message", "error", err)
			respondError(w, "failed to enqueue message", http.StatusInternalServerError)
			return
		}
	}

	// Response
	resp := SendMessageResponse{SystemID: req.SystemID}
	if len(messageIDs) == 1 {
		resp.MessageID = messageIDs[0]
	} else {
		resp.MessageID = messageIDs
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	logger.Info("message enqueued", "count", len(messageIDs), "system_id", req.SystemID)
}

// DLR Consumer: delivers callbacks to HTTP service providers
func runDLRConsumer(ctx context.Context, logger *slog.Logger, brokers []string, providersCol *mongo.Collection) {
	consumer := messaging.NewConsumer(brokers, messaging.HTTPDLRTopic, messaging.HTTPDLRGroupID)
	defer consumer.Close()

	client := &http.Client{Timeout: 10 * time.Second}

	logger.Info("dlr consumer started", "topic", messaging.HTTPDLRTopic)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		msg, err := consumer.Fetch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}

		var event models.MessageEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			consumer.Commit(ctx, msg)
			continue
		}

		// Find provider by system_id to get callback URL
		var provider models.ServiceProvider
		if err := providersCol.FindOne(ctx, bson.M{"system_id": event.SystemID}).Decode(&provider); err != nil {
			logger.Warn("provider not found for DLR", "system_id", event.SystemID)
			consumer.Commit(ctx, msg)
			continue
		}

		if provider.CallbackURL == "" {
			consumer.Commit(ctx, msg)
			continue
		}

		// Build DLR callback payload per PAiCore spec
		dlrPayload := map[string]interface{}{
			"id":               event.ID,
			"message_id":       event.MessageID,
			"system_id":        event.SystemID,
			"source_addr":      event.SourceAddr,
			"destination_addr": event.DestAddr,
			"status":           event.Status,
			"error_code":       event.ErrorCode,
			"source_addr_ton":  event.SourceAddrTON,
			"source_addr_npi":  event.SourceAddrNPI,
			"dest_addr_ton":    event.DestAddrTON,
			"dest_addr_npi":    event.DestAddrNPI,
		}

		dlrData, _ := json.Marshal(dlrPayload)

		// Deliver callback
		req, _ := http.NewRequestWithContext(ctx, "POST", provider.CallbackURL+"/dlr", 
			bytes.NewBuffer(dlrData))
		req.Header.Set("Content-Type", "application/json")

		// Add auth headers
		if provider.AuthType == "Bearer" && provider.CallbackHeaders != nil {
			if token, ok := provider.CallbackHeaders["Authorization"]; ok {
				req.Header.Set("Authorization", token)
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			logger.Error("dlr callback failed", "error", err, "url", provider.CallbackURL)
		} else {
			resp.Body.Close()
			logger.Info("dlr delivered", "message_id", event.MessageID, "status", event.Status)
		}

		consumer.Commit(ctx, msg)
	}
}

// Service Provider handlers
func handleListProviders(w http.ResponseWriter, r *http.Request, col *mongo.Collection) {
	ctx := r.Context()
	cursor, err := col.Find(ctx, bson.M{})
	if err != nil {
		respondError(w, "database error", http.StatusInternalServerError)
		return
	}
	
	var providers []models.ServiceProvider
	cursor.All(ctx, &providers)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(providers)
}

func handleCreateProvider(w http.ResponseWriter, r *http.Request, logger *slog.Logger, col *mongo.Collection) {
	var provider models.ServiceProvider
	if err := json.NewDecoder(r.Body).Decode(&provider); err != nil {
		respondError(w, "invalid request", http.StatusBadRequest)
		return
	}

	provider.ID = fmt.Sprintf("sp-%d", time.Now().UnixNano())
	provider.CreatedAt = time.Now()
	provider.Status = "active"

	ctx := r.Context()
	_, err := col.InsertOne(ctx, provider)
	if err != nil {
		respondError(w, "failed to create provider", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(provider)
	
	logger.Info("created service provider", "id", provider.ID, "system_id", provider.SystemID)
}

func handleUpdateProvider(w http.ResponseWriter, r *http.Request, logger *slog.Logger, col *mongo.Collection) {
	id := r.PathValue("id")
	
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		respondError(w, "invalid request", http.StatusBadRequest)
		return
	}

	updates["updated_at"] = time.Now()

	ctx := r.Context()
	_, err := col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	if err != nil {
		respondError(w, "update failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.Info("updated service provider", "id", id)
}

func handleDeleteProvider(w http.ResponseWriter, r *http.Request, logger *slog.Logger, col *mongo.Collection) {
	id := r.PathValue("id")
	
	ctx := r.Context()
	_, err := col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		respondError(w, "delete failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.Info("deleted service provider", "id", id)
}

// Gateway handlers
func handleListGateways(w http.ResponseWriter, r *http.Request, col *mongo.Collection) {
	ctx := r.Context()
	cursor, _ := col.Find(ctx, bson.M{})
	
	var gateways []models.Gateway
	cursor.All(ctx, &gateways)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gateways)
}

func handleCreateGateway(w http.ResponseWriter, r *http.Request, logger *slog.Logger, col *mongo.Collection) {
	var gateway models.Gateway
	if err := json.NewDecoder(r.Body).Decode(&gateway); err != nil {
		respondError(w, "invalid request", http.StatusBadRequest)
		return
	}

	gateway.ID = fmt.Sprintf("gw-%d", time.Now().UnixNano())
	gateway.CreatedAt = time.Now()
	gateway.Status = "active"

	ctx := r.Context()
	_, err := col.InsertOne(ctx, gateway)
	if err != nil {
		respondError(w, "failed to create gateway", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(gateway)
	
	logger.Info("created gateway", "id", gateway.ID, "name", gateway.Name)
}

// Helpers
func respondError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error_message": msg})
}

func defaultInt(val, def int) int {
	if val == 0 {
		return def
	}
	return val
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvSlice(key string, def []string) []string {
	if v := os.Getenv(key); v != "" {
		return []string{v}
	}
	return def
}

