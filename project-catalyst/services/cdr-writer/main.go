package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var version = "1.0.0"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting cdr-writer", "version", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configuration
	kafkaBrokers := getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"})
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	dbName := getEnv("MONGODB_DATABASE", "smsc")

	// MongoDB connection
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		os.Exit(1)
	}
	defer mongoClient.Disconnect(ctx)

	cdrsCollection := mongoClient.Database(dbName).Collection("cdrs")

	// Create indexes
	createIndexes(ctx, cdrsCollection)

	// Kafka consumer
	consumer := messaging.NewConsumer(kafkaBrokers, messaging.CDRTopic, messaging.DBInsertDataCDRGroupID)
	defer consumer.Close()

	logger.Info("cdr-writer started", "topic", messaging.CDRTopic)

	// Process CDRs
	go func() {
		batch := make([]*models.CDR, 0, 100)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				if len(batch) > 0 {
					flushBatch(ctx, logger, cdrsCollection, batch)
				}
				return
			case <-ticker.C:
				if len(batch) > 0 {
					flushBatch(ctx, logger, cdrsCollection, batch)
					batch = batch[:0]
				}
			default:
				msg, err := consumer.Fetch(ctx)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					continue
				}

				var cdr models.CDR
				if err := json.Unmarshal(msg.Value, &cdr); err != nil {
					logger.Error("failed to unmarshal cdr", "error", err)
					consumer.Commit(ctx, msg)
					continue
				}

				batch = append(batch, &cdr)
				consumer.Commit(ctx, msg)

				// Flush if batch is full
				if len(batch) >= 100 {
					flushBatch(ctx, logger, cdrsCollection, batch)
					batch = batch[:0]
				}
			}
		}
	}()

	// Wait for shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down cdr-writer")
	cancel()
}

func flushBatch(ctx context.Context, logger *slog.Logger, coll *mongo.Collection, batch []*models.CDR) {
	if len(batch) == 0 {
		return
	}

	docs := make([]interface{}, len(batch))
	for i, cdr := range batch {
		docs[i] = cdr
	}

	result, err := coll.InsertMany(ctx, docs)
	if err != nil {
		logger.Error("failed to insert cdrs", "error", err, "count", len(batch))
		return
	}

	logger.Info("inserted cdrs", "count", len(result.InsertedIDs))
}

func createIndexes(ctx context.Context, coll *mongo.Collection) {
	indexes := []mongo.IndexModel{
		{Keys: map[string]int{"message_id": 1}},
		{Keys: map[string]int{"created_at": -1}},
		{Keys: map[string]int{"origin_network_id": 1}},
		{Keys: map[string]int{"dest_network_id": 1}},
		{Keys: map[string]int{"status": 1}},
	}
	coll.Indexes().CreateMany(ctx, indexes)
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
