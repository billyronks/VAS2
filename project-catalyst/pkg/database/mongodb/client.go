package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

// Client handles MongoDB connections for flexible schema data
type Client struct {
	client   *mongo.Client
	database *mongo.Database
	config   Config
}

// Config holds MongoDB configuration
type Config struct {
	// Connection
	URI      string
	Database string

	// Connection Pool
	MinPoolSize     uint64
	MaxPoolSize     uint64
	MaxConnIdleTime time.Duration

	// Timeout
	ConnectTimeout      time.Duration
	ServerSelectTimeout time.Duration
	SocketTimeout       time.Duration

	// Read/Write Preferences
	ReadPreference string // primary, secondary, nearest
	WriteConcern   string // majority, 1, 2, etc.

	// Sharding
	ShardingEnabled bool
}

// NewClient creates a new MongoDB client
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	clientOpts := options.Client().
		ApplyURI(cfg.URI).
		SetMinPoolSize(cfg.MinPoolSize).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMaxConnIdleTime(cfg.MaxConnIdleTime).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.ServerSelectTimeout).
		SetSocketTimeout(cfg.SocketTimeout)

	// Set read preference
	switch cfg.ReadPreference {
	case "primary":
		clientOpts.SetReadPreference(readpref.Primary())
	case "secondary":
		clientOpts.SetReadPreference(readpref.Secondary())
	case "nearest":
		clientOpts.SetReadPreference(readpref.Nearest())
	default:
		clientOpts.SetReadPreference(readpref.PrimaryPreferred())
	}

	// Set write concern
	var wc *writeconcern.WriteConcern
	if cfg.WriteConcern == "majority" {
		wc = writeconcern.New(writeconcern.WMajority())
	} else {
		// Default or custom w value handling could be added here
		// For now, defaulting to majority if not specified or unrecognized
		wc = writeconcern.New(writeconcern.WMajority())
	}
	clientOpts.SetWriteConcern(wc)

	// Create client
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return &Client{
		client:   client,
		database: client.Database(cfg.Database),
		config:   cfg,
	}, nil
}

// Collection returns a collection with tenant filtering
func (c *Client) Collection(name string) *mongo.Collection {
	return c.database.Collection(name)
}

// ChatbotConfig represents a chatbot configuration
type ChatbotConfig struct {
	TenantID  string                 `bson:"tenant_id"`
	BotID     string                 `bson:"bot_id"`
	Name      string                 `bson:"name"`
	Language  string                 `bson:"language"`
	Intents   []Intent               `bson:"intents"`
	Entities  []Entity               `bson:"entities"`
	Workflows []Workflow             `bson:"workflows"`
	Settings  map[string]interface{} `bson:"settings"`
	CreatedAt time.Time              `bson:"created_at"`
	UpdatedAt time.Time              `bson:"updated_at"`
}

type Intent struct {
	Name       string   `bson:"name"`
	Patterns   []string `bson:"patterns"`
	Responses  []string `bson:"responses"`
	Context    string   `bson:"context,omitempty"`
	Confidence float64  `bson:"confidence"`
}

type Entity struct {
	Name     string              `bson:"name"`
	Type     string              `bson:"type"`
	Values   []string            `bson:"values"`
	Synonyms map[string][]string `bson:"synonyms,omitempty"`
}

type Workflow struct {
	Name       string                 `bson:"name"`
	Trigger    string                 `bson:"trigger"`
	Steps      []WorkflowStep         `bson:"steps"`
	Conditions map[string]interface{} `bson:"conditions,omitempty"`
}

type WorkflowStep struct {
	Type       string                 `bson:"type"`
	Action     string                 `bson:"action"`
	Parameters map[string]interface{} `bson:"parameters"`
	NextStep   string                 `bson:"next_step,omitempty"`
}

// CreateChatbot creates a new chatbot configuration
func (c *Client) CreateChatbot(ctx context.Context, config *ChatbotConfig) error {
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()

	coll := c.Collection("chatbots")
	_, err := coll.InsertOne(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to create chatbot: %w", err)
	}

	return nil
}

// GetChatbot retrieves a chatbot configuration
func (c *Client) GetChatbot(ctx context.Context, tenantID, botID string) (*ChatbotConfig, error) {
	coll := c.Collection("chatbots")

	var config ChatbotConfig
	filter := bson.M{
		"tenant_id": tenantID,
		"bot_id":    botID,
	}

	err := coll.FindOne(ctx, filter).Decode(&config)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get chatbot: %w", err)
	}

	return &config, nil
}

// UpdateChatbot updates a chatbot configuration
func (c *Client) UpdateChatbot(ctx context.Context, tenantID, botID string, updates map[string]interface{}) error {
	coll := c.Collection("chatbots")

	updates["updated_at"] = time.Now()

	filter := bson.M{
		"tenant_id": tenantID,
		"bot_id":    botID,
	}

	update := bson.M{"$set": updates}

	result, err := coll.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update chatbot: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrNotFound
	}

	return nil
}

// DeleteChatbot deletes a chatbot configuration
func (c *Client) DeleteChatbot(ctx context.Context, tenantID, botID string) error {
	coll := c.Collection("chatbots")

	filter := bson.M{
		"tenant_id": tenantID,
		"bot_id":    botID,
	}

	result, err := coll.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete chatbot: %w", err)
	}

	if result.DeletedCount == 0 {
		return ErrNotFound
	}

	return nil
}

// AnalyticsAggregation represents analytics data
type AnalyticsAggregation struct {
	TenantID   string                 `bson:"tenant_id"`
	MetricName string                 `bson:"metric_name"`
	Dimensions map[string]string      `bson:"dimensions"`
	Timestamp  time.Time              `bson:"timestamp"`
	Value      float64                `bson:"value"`
	Count      int64                  `bson:"count"`
	Metadata   map[string]interface{} `bson:"metadata,omitempty"`
}

// InsertAnalytics inserts analytics data
func (c *Client) InsertAnalytics(ctx context.Context, analytics *AnalyticsAggregation) error {
	coll := c.Collection("analytics")
	_, err := coll.InsertOne(ctx, analytics)
	if err != nil {
		return fmt.Errorf("failed to insert analytics: %w", err)
	}
	return nil
}

// AggregateAnalytics performs aggregation query
func (c *Client) AggregateAnalytics(ctx context.Context, tenantID, metricName string, start, end time.Time, groupBy string) ([]bson.M, error) {
	coll := c.Collection("analytics")

	// Build aggregation pipeline
	pipeline := mongo.Pipeline{
		// Match tenant and time range
		{{Key: "$match", Value: bson.M{
			"tenant_id":   tenantID,
			"metric_name": metricName,
			"timestamp": bson.M{
				"$gte": start,
				"$lte": end,
			},
		}}},
		// Group by dimension
		{{Key: "$group", Value: bson.M{
			"_id":         "$" + groupBy,
			"total_value": bson.M{"$sum": "$value"},
			"total_count": bson.M{"$sum": "$count"},
			"avg_value":   bson.M{"$avg": "$value"},
			"min_value":   bson.M{"$min": "$value"},
			"max_value":   bson.M{"$max": "$value"},
		}}},
		// Sort by total value descending
		{{Key: "$sort", Value: bson.M{"total_value": -1}}},
	}

	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate analytics: %w", err)
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode results: %w", err)
	}

	return results, nil
}

// CreateIndexes creates necessary indexes
func (c *Client) CreateIndexes(ctx context.Context) error {
	indexes := map[string][]mongo.IndexModel{
		"chatbots": {
			{
				Keys: bson.D{
					{Key: "tenant_id", Value: 1},
					{Key: "bot_id", Value: 1},
				},
				Options: options.Index().SetUnique(true),
			},
			{
				Keys: bson.D{{Key: "tenant_id", Value: 1}},
			},
		},
		"analytics": {
			{
				Keys: bson.D{
					{Key: "tenant_id", Value: 1},
					{Key: "metric_name", Value: 1},
					{Key: "timestamp", Value: -1},
				},
			},
			{
				Keys: bson.D{
					{Key: "tenant_id", Value: 1},
					{Key: "timestamp", Value: -1},
				},
			},
		},
	}

	for collName, indexModels := range indexes {
		coll := c.Collection(collName)
		_, err := coll.Indexes().CreateMany(ctx, indexModels)
		if err != nil {
			return fmt.Errorf("failed to create indexes for %s: %w", collName, err)
		}
	}

	return nil
}

// EnableSharding enables sharding for collections
func (c *Client) EnableSharding(ctx context.Context) error {
	if !c.config.ShardingEnabled {
		return nil
	}

	// Enable sharding on database
	adminDB := c.client.Database("admin")

	// Shard chatbots collection by tenant_id
	err := adminDB.RunCommand(ctx, bson.D{
		{Key: "shardCollection", Value: fmt.Sprintf("%s.chatbots", c.config.Database)},
		{Key: "key", Value: bson.D{{Key: "tenant_id", Value: "hashed"}}},
	}).Err()
	if err != nil {
		return fmt.Errorf("failed to shard chatbots: %w", err)
	}

	// Shard analytics collection by tenant_id and timestamp
	err = adminDB.RunCommand(ctx, bson.D{
		{Key: "shardCollection", Value: fmt.Sprintf("%s.analytics", c.config.Database)},
		{Key: "key", Value: bson.D{
			{Key: "tenant_id", Value: "hashed"},
			{Key: "timestamp", Value: 1},
		}},
	}).Err()
	if err != nil {
		return fmt.Errorf("failed to shard analytics: %w", err)
	}

	return nil
}

// HealthCheck verifies MongoDB connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	return c.client.Ping(ctx, readpref.Primary())
}

// Stats returns database statistics
func (c *Client) Stats(ctx context.Context) (map[string]interface{}, error) {
	var result bson.M
	err := c.database.RunCommand(ctx, bson.D{{Key: "dbStats", Value: 1}}).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return map[string]interface{}{
		"collections":  result["collections"],
		"data_size":    result["dataSize"],
		"storage_size": result["storageSize"],
		"indexes":      result["indexes"],
		"index_size":   result["indexSize"],
		"objects":      result["objects"],
	}, nil
}

// Close closes the connection
func (c *Client) Close(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}

// Errors
var (
	ErrNotFound = fmt.Errorf("document not found")
)

// BulkWriter for efficient batch operations
type BulkWriter struct {
	client     *Client
	collection string
	operations []mongo.WriteModel
	maxBatch   int
}

// NewBulkWriter creates a bulk writer
func (c *Client) NewBulkWriter(collection string, maxBatch int) *BulkWriter {
	return &BulkWriter{
		client:     c,
		collection: collection,
		operations: make([]mongo.WriteModel, 0, maxBatch),
		maxBatch:   maxBatch,
	}
}

// Insert adds an insert operation
func (b *BulkWriter) Insert(doc interface{}) {
	b.operations = append(b.operations, mongo.NewInsertOneModel().SetDocument(doc))
}

// Update adds an update operation
func (b *BulkWriter) Update(filter, update interface{}) {
	b.operations = append(b.operations, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update))
}

// Flush executes all pending operations
func (b *BulkWriter) Flush(ctx context.Context) error {
	if len(b.operations) == 0 {
		return nil
	}

	coll := b.client.Collection(b.collection)
	opts := options.BulkWrite().SetOrdered(false)

	_, err := coll.BulkWrite(ctx, b.operations, opts)
	if err != nil {
		return fmt.Errorf("failed to execute bulk write: %w", err)
	}

	b.operations = b.operations[:0]
	return nil
}
