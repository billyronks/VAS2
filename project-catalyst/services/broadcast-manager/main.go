package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var version = "1.0.0"

// BroadcastTask per PAiCore spec
type BroadcastTask struct {
	ID                string    `json:"id" bson:"_id"`
	Name              string    `json:"name" bson:"name"`
	Description       string    `json:"description" bson:"description"`
	ServiceProviderID string    `json:"service_provider_id" bson:"service_provider_id"`
	SenderID          string    `json:"sender_id" bson:"sender_id"`
	Status            string    `json:"status" bson:"status"` // CREATING, CREATED, PENDING, PROCESSING, COMPLETE
	
	// Addressing
	SourceAddrTON int `json:"source_addr_ton" bson:"source_addr_ton"`
	SourceAddrNPI int `json:"source_addr_npi" bson:"source_addr_npi"`
	DestAddrTON   int `json:"dest_addr_ton" bson:"dest_addr_ton"`
	DestAddrNPI   int `json:"dest_addr_npi" bson:"dest_addr_npi"`
	
	// Options
	DataCoding int  `json:"data_coding" bson:"data_coding"`
	RequestDLR bool `json:"request_dlr" bson:"request_dlr"`
	
	// Schedule
	StartDate        time.Time `json:"start_date" bson:"start_date"`
	MaxExecutionDate time.Time `json:"max_execution_date" bson:"max_execution_date"`
	
	// Stats
	TotalRecipients int `json:"total_recipients" bson:"total_recipients"`
	SentCount       int `json:"sent_count" bson:"sent_count"`
	DeliveredCount  int `json:"delivered_count" bson:"delivered_count"`
	FailedCount     int `json:"failed_count" bson:"failed_count"`
	
	// Timestamps
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
	CompletedAt time.Time `json:"completed_at,omitempty" bson:"completed_at,omitempty"`
}

// BroadcastRecipient stores each recipient from CSV
type BroadcastRecipient struct {
	BroadcastID string `json:"broadcast_id" bson:"broadcast_id"`
	Source      string `json:"source" bson:"source"`
	Destination string `json:"destination" bson:"destination"`
	Message     string `json:"message" bson:"message"`
	Status      string `json:"status" bson:"status"` // PENDING, SENT, DELIVERED, FAILED
	MessageID   string `json:"message_id,omitempty" bson:"message_id,omitempty"`
	SentAt      time.Time `json:"sent_at,omitempty" bson:"sent_at,omitempty"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting broadcast-manager", "version", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Config
	kafkaBrokers := getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"})
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	httpPort := getEnv("HTTP_PORT", "8093")
	batchSize, _ := strconv.Atoi(getEnv("BATCH_SIZE", "1000"))
	uploadDir := getEnv("UPLOAD_DIR", "/tmp/broadcast")

	os.MkdirAll(uploadDir, 0755)

	// MongoDB
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("mongo connect failed", "error", err)
		os.Exit(1)
	}
	defer mongoClient.Disconnect(ctx)

	db := mongoClient.Database("smsc")
	tasksCol := db.Collection("broadcast_tasks")
	recipientsCol := db.Collection("broadcast_recipients")

	// Kafka
	producer := messaging.NewProducer(kafkaBrokers, messaging.PreMessageTopic, "broadcast")
	defer producer.Close()

	// HTTP Server
	mux := http.NewServeMux()

	// List broadcasts
	mux.HandleFunc("GET /api/v1/broadcasts", func(w http.ResponseWriter, r *http.Request) {
		cursor, _ := tasksCol.Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
		var tasks []BroadcastTask
		cursor.All(r.Context(), &tasks)
		json.NewEncoder(w).Encode(tasks)
	})

	// Create broadcast (upload CSV)
	mux.HandleFunc("POST /api/v1/broadcasts", func(w http.ResponseWriter, r *http.Request) {
		handleCreateBroadcast(w, r, logger, tasksCol, recipientsCol, uploadDir)
	})

	// Get broadcast details
	mux.HandleFunc("GET /api/v1/broadcasts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var task BroadcastTask
		if err := tasksCol.FindOne(r.Context(), bson.M{"_id": id}).Decode(&task); err != nil {
			http.Error(w, "not found", 404)
			return
		}
		json.NewEncoder(w).Encode(task)
	})

	// Start broadcast
	mux.HandleFunc("POST /api/v1/broadcasts/{id}/start", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		handleStartBroadcast(w, r, logger, id, tasksCol, recipientsCol, producer, batchSize)
	})

	// Download report
	mux.HandleFunc("GET /api/v1/broadcasts/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		handleDownloadReport(w, r, r.PathValue("id"), recipientsCol)
	})

	// Health
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	server := &http.Server{Addr: ":" + httpPort, Handler: mux}

	go func() {
		logger.Info("broadcast-manager listening", "port", httpPort)
		server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	server.Shutdown(ctx)
}

func handleCreateBroadcast(w http.ResponseWriter, r *http.Request, logger *slog.Logger,
	tasksCol, recipientsCol *mongo.Collection, uploadDir string) {

	// Parse multipart form
	if err := r.ParseMultipartForm(512 << 20); err != nil { // 512MB max
		http.Error(w, "failed to parse form", 400)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", 400)
		return
	}
	defer file.Close()

	// Create task
	taskID := fmt.Sprintf("broadcast-%d", time.Now().UnixNano())
	task := BroadcastTask{
		ID:          taskID,
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		SenderID:    r.FormValue("sender_id"),
		Status:      "CREATING",
		DataCoding:  parseIntDefault(r.FormValue("data_coding"), 0),
		RequestDLR:  r.FormValue("request_dlr") == "true",
		CreatedAt:   time.Now(),
	}

	// Parse schedule
	if startStr := r.FormValue("start_date"); startStr != "" {
		task.StartDate, _ = time.Parse(time.RFC3339, startStr)
	}

	ctx := r.Context()
	tasksCol.InsertOne(ctx, task)

	// Process CSV in background
	go func() {
		processCSV(context.Background(), logger, file, header.Filename, taskID, tasksCol, recipientsCol)
	}()

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(task)
}

func processCSV(ctx context.Context, logger *slog.Logger, file io.Reader, filename, taskID string,
	tasksCol, recipientsCol *mongo.Collection) {

	reader := csv.NewReader(file)
	
	// Read header
	header, err := reader.Read()
	if err != nil {
		logger.Error("failed to read csv header", "error", err)
		tasksCol.UpdateOne(ctx, bson.M{"_id": taskID}, bson.M{"$set": bson.M{"status": "FAILED"}})
		return
	}

	// Map columns
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.ToLower(strings.TrimSpace(col))] = i
	}

	var recipients []interface{}
	var total int

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		recipient := BroadcastRecipient{
			BroadcastID: taskID,
			Status:      "PENDING",
		}

		if idx, ok := colMap["source"]; ok && idx < len(record) {
			recipient.Source = record[idx]
		}
		if idx, ok := colMap["destination"]; ok && idx < len(record) {
			recipient.Destination = record[idx]
		}
		if idx, ok := colMap["message"]; ok && idx < len(record) {
			recipient.Message = record[idx]
		}

		if recipient.Destination == "" {
			continue
		}

		recipients = append(recipients, recipient)
		total++

		// Batch insert every 1000
		if len(recipients) >= 1000 {
			recipientsCol.InsertMany(ctx, recipients)
			recipients = recipients[:0]
		}
	}

	// Insert remaining
	if len(recipients) > 0 {
		recipientsCol.InsertMany(ctx, recipients)
	}

	// Update task status
	tasksCol.UpdateOne(ctx, bson.M{"_id": taskID}, bson.M{
		"$set": bson.M{
			"status":           "CREATED",
			"total_recipients": total,
			"updated_at":       time.Now(),
		},
	})

	logger.Info("csv processed", "task_id", taskID, "recipients", total)
}

func handleStartBroadcast(w http.ResponseWriter, r *http.Request, logger *slog.Logger,
	taskID string, tasksCol, recipientsCol *mongo.Collection, producer *messaging.Producer, batchSize int) {

	ctx := r.Context()

	// Update status to PROCESSING
	tasksCol.UpdateOne(ctx, bson.M{"_id": taskID}, bson.M{
		"$set": bson.M{"status": "PROCESSING", "updated_at": time.Now()},
	})

	// Process in background
	go func() {
		processBroadcast(context.Background(), logger, taskID, tasksCol, recipientsCol, producer, batchSize)
	}()

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"status": "processing"})
}

func processBroadcast(ctx context.Context, logger *slog.Logger, taskID string,
	tasksCol, recipientsCol *mongo.Collection, producer *messaging.Producer, batchSize int) {

	var task BroadcastTask
	if err := tasksCol.FindOne(ctx, bson.M{"_id": taskID}).Decode(&task); err != nil {
		return
	}

	cursor, err := recipientsCol.Find(ctx, bson.M{"broadcast_id": taskID, "status": "PENDING"})
	if err != nil {
		return
	}
	defer cursor.Close(ctx)

	var sentCount int

	for cursor.Next(ctx) {
		var recipient BroadcastRecipient
		if err := cursor.Decode(&recipient); err != nil {
			continue
		}

		// Create MessageEvent
		messageID := fmt.Sprintf("%d-%d", time.Now().UnixNano(), sentCount)
		event := &models.MessageEvent{
			ID:                 messageID,
			MessageID:          messageID,
			SourceAddr:         task.SenderID,
			SourceAddrTON:      defaultInt(task.SourceAddrTON, 5),
			SourceAddrNPI:      defaultInt(task.SourceAddrNPI, 0),
			DestAddr:           recipient.Destination,
			DestAddrTON:        defaultInt(task.DestAddrTON, 1),
			DestAddrNPI:        defaultInt(task.DestAddrNPI, 1),
			ShortMessage:       recipient.Message,
			DataCoding:         task.DataCoding,
			RegisteredDelivery: boolToInt(task.RequestDLR),
			OriginProtocol:     "HTTP",
			OriginNetworkType:  "SP",
			CreatedAt:          time.Now(),
			ReceiveTime:        time.Now().UnixMilli(),
		}

		eventData, _ := json.Marshal(event)
		if err := producer.Publish(ctx, []byte(messageID), eventData); err != nil {
			logger.Error("failed to publish", "error", err)
			continue
		}

		// Update recipient status
		recipientsCol.UpdateOne(ctx, bson.M{"broadcast_id": taskID, "destination": recipient.Destination}, bson.M{
			"$set": bson.M{"status": "SENT", "message_id": messageID, "sent_at": time.Now()},
		})

		sentCount++

		// Update task progress periodically
		if sentCount%1000 == 0 {
			tasksCol.UpdateOne(ctx, bson.M{"_id": taskID}, bson.M{
				"$set": bson.M{"sent_count": sentCount, "updated_at": time.Now()},
			})
		}
	}

	// Mark complete
	tasksCol.UpdateOne(ctx, bson.M{"_id": taskID}, bson.M{
		"$set": bson.M{
			"status":       "COMPLETE",
			"sent_count":   sentCount,
			"completed_at": time.Now(),
			"updated_at":   time.Now(),
		},
	})

	logger.Info("broadcast complete", "task_id", taskID, "sent", sentCount)
}

func handleDownloadReport(w http.ResponseWriter, r *http.Request, taskID string, recipientsCol *mongo.Collection) {
	ctx := r.Context()
	cursor, _ := recipientsCol.Find(ctx, bson.M{"broadcast_id": taskID})
	defer cursor.Close(ctx)

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=broadcast-%s-report.csv", taskID))

	writer := csv.NewWriter(w)
	writer.Write([]string{"broadcast_id", "message_id", "destination", "status", "message", "sent_at"})

	for cursor.Next(ctx) {
		var r BroadcastRecipient
		cursor.Decode(&r)
		writer.Write([]string{r.BroadcastID, r.MessageID, r.Destination, r.Status, r.Message, r.SentAt.Format(time.RFC3339)})
	}
	writer.Flush()
}

// Helpers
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

func parseIntDefault(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

func defaultInt(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
