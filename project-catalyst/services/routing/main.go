package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"regexp"
	"sync"
	"syscall"

	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"github.com/segmentio/kafka-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	version = "1.0.0"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting routing-module", "version", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configuration
	kafkaBrokers := getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"})
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")

	// MongoDB for routing rules
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		os.Exit(1)
	}
	defer mongoClient.Disconnect(ctx)

	rulesCollection := mongoClient.Database("smsc").Collection("routing_rules")

	// Kafka Producer for dynamic topics
	producer := messaging.NewDynamicProducer(kafkaBrokers)
	defer producer.Close()

	// CDR Producer
	cdrProducer := messaging.NewProducer(kafkaBrokers, messaging.CDRTopic, "routing-cdr")
	defer cdrProducer.Close()

	// Start message routing consumer
	go runMessageRouter(ctx, logger, kafkaBrokers, rulesCollection, producer, cdrProducer)

	// Start DLR routing consumer  
	go runDLRRouter(ctx, logger, kafkaBrokers, rulesCollection, producer, cdrProducer)

	// Wait for shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down routing-module")
	cancel()
}

// runMessageRouter consumes from pre.message and routes to network-specific topics
func runMessageRouter(ctx context.Context, logger *slog.Logger, brokers []string, 
	rules *mongo.Collection, producer *messaging.DynamicProducer, cdrProducer *messaging.Producer) {
	
	consumer := messaging.NewConsumer(brokers, messaging.PreMessageTopic, messaging.RoutingMessageGroupID)
	defer consumer.Close()

	logger.Info("message router started", "topic", messaging.PreMessageTopic)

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
			logger.Error("failed to fetch message", "error", err)
			continue
		}

		var event models.MessageEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			logger.Error("failed to unmarshal message", "error", err)
			consumer.Commit(ctx, msg)
			continue
		}

		// Find matching routing rule
		rule, err := findMatchingRule(ctx, rules, &event)
		if err != nil || rule == nil {
			logger.Warn("no routing rule matched", "message_id", event.MessageID, "dest", event.DestAddr)
			// Generate failure CDR
			publishFailureCDR(ctx, cdrProducer, &event, "NO_ROUTE")
			consumer.Commit(ctx, msg)
			continue
		}

		// Apply actions
		applyActions(&event, &rule.Actions)
		event.RoutingID = rule.Priority

		// Route to destination(s)
		for _, dest := range rule.Destinations {
			event.DestNetworkID = dest.NetworkID
			event.DestNetworkType = dest.NetworkType
			event.DestProtocol = dest.Protocol

			topic := messaging.NetworkTopic(string(rune(dest.NetworkID)), dest.Protocol)
			
			data, _ := json.Marshal(event)
			if err := producer.Publish(ctx, topic, []byte(event.MessageID), data); err != nil {
				logger.Error("failed to publish to network topic", "topic", topic, "error", err)
				continue
			}

			logger.Info("routed message", "message_id", event.MessageID, "topic", topic)
			break // Use first successful destination
		}

		consumer.Commit(ctx, msg)
	}
}

// runDLRRouter consumes from pre.deliver and routes DLRs to http.dlr or smpp.dlr
func runDLRRouter(ctx context.Context, logger *slog.Logger, brokers []string,
	rules *mongo.Collection, producer *messaging.DynamicProducer, cdrProducer *messaging.Producer) {
	
	consumer := messaging.NewConsumer(brokers, messaging.PreDeliverTopic, messaging.RoutingDeliveryGroupID)
	defer consumer.Close()

	logger.Info("DLR router started", "topic", messaging.PreDeliverTopic)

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

		// Determine DLR destination based on origin protocol
		var dlrTopic string
		switch event.OriginProtocol {
		case "HTTP":
			dlrTopic = messaging.HTTPDLRTopic
		case "SMPP":
			dlrTopic = messaging.SMPPDLRTopic
		default:
			dlrTopic = messaging.HTTPDLRTopic
		}

		data, _ := json.Marshal(event)
		if err := producer.Publish(ctx, dlrTopic, []byte(event.MessageID), data); err != nil {
			logger.Error("failed to publish DLR", "topic", dlrTopic, "error", err)
		} else {
			logger.Info("routed DLR", "message_id", event.MessageID, "topic", dlrTopic, "status", event.Status)
		}

		// Generate DLR CDR
		cdr := models.NewCDRFromMessage(&event, event.Status)
		cdr.Type = models.CDRTypeDLR
		cdrData, _ := json.Marshal(cdr)
		cdrProducer.Publish(ctx, []byte(cdr.MessageID), cdrData)

		consumer.Commit(ctx, msg)
	}
}

// findMatchingRule finds first matching rule by priority
func findMatchingRule(ctx context.Context, coll *mongo.Collection, event *models.MessageEvent) (*models.RoutingRule, error) {
	cursor, err := coll.Find(ctx, bson.M{"is_active": true}, options.Find().SetSort(bson.D{{Key: "priority", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var rule models.RoutingRule
		if err := cursor.Decode(&rule); err != nil {
			continue
		}

		if matchesFilters(event, &rule.Filters) {
			return &rule, nil
		}
	}

	return nil, nil
}

var regexCache = sync.Map{} // Cache compiled regexes

func matchesFilters(event *models.MessageEvent, filters *models.RoutingFilters) bool {
	if filters.RegexSourceAddr != "" && !matchRegex(filters.RegexSourceAddr, event.SourceAddr) {
		return false
	}
	if filters.RegexDestAddr != "" && !matchRegex(filters.RegexDestAddr, event.DestAddr) {
		return false
	}
	if filters.RegexShortMessage != "" && !matchRegex(filters.RegexShortMessage, event.ShortMessage) {
		return false
	}
	if filters.RegexIMSI != "" && !matchRegex(filters.RegexIMSI, event.IMSI) {
		return false
	}
	if filters.IsSRIResponse && !event.IsSRIResponse {
		return false
	}
	return true
}

func matchRegex(pattern, value string) bool {
	if pattern == "" {
		return true
	}
	
	cached, ok := regexCache.Load(pattern)
	if ok {
		return cached.(*regexp.Regexp).MatchString(value)
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	regexCache.Store(pattern, re)
	return re.MatchString(value)
}

func applyActions(event *models.MessageEvent, actions *models.RoutingActions) {
	if actions.NewSourceAddr != "" {
		event.SourceAddr = actions.NewSourceAddr
	}
	if actions.NewDestAddr != "" {
		event.DestAddr = actions.NewDestAddr
	}
	if actions.NewSourceAddrTON != nil {
		event.SourceAddrTON = *actions.NewSourceAddrTON
	}
	if actions.NewSourceAddrNPI != nil {
		event.SourceAddrNPI = *actions.NewSourceAddrNPI
	}
	if actions.NewDestAddrTON != nil {
		event.DestAddrTON = *actions.NewDestAddrTON
	}
	if actions.NewDestAddrNPI != nil {
		event.DestAddrNPI = *actions.NewDestAddrNPI
	}
	if actions.NewShortMessage != "" {
		event.ShortMessage = actions.NewShortMessage
	}
}

func publishFailureCDR(ctx context.Context, producer *messaging.Producer, event *models.MessageEvent, reason string) {
	cdr := models.NewCDRFromMessage(event, "FAILED")
	cdr.ErrorCode = 88 // No route
	cdrData, _ := json.Marshal(cdr)
	producer.Publish(ctx, []byte(cdr.MessageID), cdrData)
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
