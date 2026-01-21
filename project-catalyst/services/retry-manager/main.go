package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"github.com/redis/go-redis/v9"
)

var version = "1.0.0"

// RetryEntry stored in Redis sorted set
type RetryEntry struct {
	MessageEvent models.MessageEvent `json:"event"`
	NextSendTime int64               `json:"next_send_time"` // Unix seconds
	IsLastRetry  bool                `json:"is_last_retry"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting retry-manager", "version", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configuration
	kafkaBrokers := getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"})
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	
	// Retry settings (from PAiCore)
	firstDueDelay, _ := strconv.Atoi(getEnv("FIRST_DUE_DELAY", "5"))       // 5 seconds
	maxDueDelay, _ := strconv.Atoi(getEnv("MAX_DUE_DELAY", "3600"))        // 1 hour
	retryMultiplier, _ := strconv.ParseFloat(getEnv("RETRY_MULTIPLIER", "2.0"), 64)

	// Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})
	defer rdb.Close()

	// Kafka consumer for retry topic
	consumer := messaging.NewConsumer(kafkaBrokers, messaging.RetriesTopic, messaging.RetriesGroupID)
	defer consumer.Close()

	// Dynamic producer for re-publishing
	producer := messaging.NewDynamicProducer(kafkaBrokers)
	defer producer.Close()

	logger.Info("retry-manager started", "topic", messaging.RetriesTopic)

	// Consumer thread: read from Kafka, schedule in Redis
	go runConsumer(ctx, logger, consumer, rdb, firstDueDelay, maxDueDelay, retryMultiplier)

	// Producer thread: poll Redis, republish due messages
	go runProducer(ctx, logger, rdb, producer)

	// Wait for shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down retry-manager")
	cancel()
}

// runConsumer reads failed messages from retries topic and schedules them
func runConsumer(ctx context.Context, logger *slog.Logger, consumer *messaging.Consumer, 
	rdb *redis.Client, firstDueDelay, maxDueDelay int, multiplier float64) {

	const retrySetKey = "smsc:retries:scheduled"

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
			logger.Error("failed to unmarshal retry message", "error", err)
			consumer.Commit(ctx, msg)
			continue
		}

		// Validate
		if event.ReceiveTime == 0 {
			logger.Warn("invalid receive time, discarding", "message_id", event.MessageID)
			consumer.Commit(ctx, msg)
			continue
		}

		// Calculate times per PAiCore spec
		validityPeriodMs := int64(event.ValidityPeriod) * 1000 // Assuming seconds
		if validityPeriodMs == 0 {
			validityPeriodMs = 3600000 // 1 hour default
		}
		expiredTime := event.ReceiveTime + validityPeriodMs

		// Check if already expired
		if time.Now().UnixMilli() > expiredTime {
			logger.Info("message validity expired", "message_id", event.MessageID)
			consumer.Commit(ctx, msg)
			continue
		}

		// Calculate current due delay
		var currentDueDelay int
		if event.RetryNumber == 1 {
			currentDueDelay = firstDueDelay
		} else {
			currentDueDelay = int(float64(event.DueDelay) * multiplier)
		}

		// Update accumulated time
		event.AccumulatedTime += currentDueDelay

		// Calculate next due delay for future
		nextDueDelay := int(float64(currentDueDelay) * multiplier)
		event.DueDelay = currentDueDelay

		// Calculate next send time
		nextSendTime := time.Now().Unix() + int64(currentDueDelay)

		// Determine if this is the last retry
		isLastRetry := (event.AccumulatedTime+nextDueDelay > maxDueDelay) || 
			(nextSendTime*1000 > expiredTime)
		event.IsLastRetry = isLastRetry

		// Store in Redis sorted set (score = nextSendTime)
		entry := RetryEntry{
			MessageEvent: event,
			NextSendTime: nextSendTime,
			IsLastRetry:  isLastRetry,
		}
		
		entryData, _ := json.Marshal(entry)
		
		err = rdb.ZAdd(ctx, retrySetKey, redis.Z{
			Score:  float64(nextSendTime),
			Member: string(entryData),
		}).Err()

		if err != nil {
			logger.Error("failed to schedule retry", "error", err)
		} else {
			logger.Info("scheduled retry", 
				"message_id", event.MessageID, 
				"retry", event.RetryNumber,
				"delay_secs", currentDueDelay,
				"is_last", isLastRetry)
		}

		consumer.Commit(ctx, msg)
	}
}

// runProducer polls Redis every second and republishes due messages
func runProducer(ctx context.Context, logger *slog.Logger, rdb *redis.Client, 
	producer *messaging.DynamicProducer) {

	const retrySetKey = "smsc:retries:scheduled"
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now().Unix()

			// Get all messages due for retry (score <= now)
			results, err := rdb.ZRangeByScore(ctx, retrySetKey, &redis.ZRangeBy{
				Min: "-inf",
				Max: fmt.Sprintf("%d", now),
			}).Result()

			if err != nil {
				logger.Error("failed to query retries", "error", err)
				continue
			}

			for _, result := range results {
				var entry RetryEntry
				if err := json.Unmarshal([]byte(result), &entry); err != nil {
					continue
				}

				event := entry.MessageEvent

				// Determine destination topic based on protocol
				topic := messaging.NetworkTopic(
					strconv.Itoa(event.DestNetworkID), 
					event.DestProtocol,
				)

				// Republish
				eventData, _ := json.Marshal(event)
				if err := producer.Publish(ctx, topic, []byte(event.MessageID), eventData); err != nil {
					logger.Error("failed to republish retry", "error", err, "message_id", event.MessageID)
					continue
				}

				// Remove from sorted set
				rdb.ZRem(ctx, retrySetKey, result)

				logger.Info("republished retry", 
					"message_id", event.MessageID,
					"topic", topic,
					"is_last", entry.IsLastRetry)
			}
		}
	}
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
