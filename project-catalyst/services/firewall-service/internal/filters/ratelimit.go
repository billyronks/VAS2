package filters

import (
	"context"
	"sync"
	"time"

	"github.com/project-catalyst/pkg/database/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// LimitFetcher defines the interface for retrieving rate limits
type LimitFetcher interface {
	GetLimit(ctx context.Context, sender string) (int, time.Duration, error)
}

// RateLimitConfig represents the document in MongoDB
type RateLimitConfig struct {
	Sender string `bson:"sender"`
	Limit  int    `bson:"limit"`
	Window int    `bson:"window_seconds"` // Window in seconds
}

// MongoLimitFetcher fetches limits from MongoDB with caching
type MongoLimitFetcher struct {
	client        *mongodb.Client
	defaultLimit  int
	defaultWindow time.Duration
	cache         sync.Map // Simple in-memory cache: sender -> RateLimitConfig
}

func NewMongoLimitFetcher(client *mongodb.Client, defaultLimit int, defaultWindow time.Duration) *MongoLimitFetcher {
	return &MongoLimitFetcher{
		client:        client,
		defaultLimit:  defaultLimit,
		defaultWindow: defaultWindow,
	}
}

func (f *MongoLimitFetcher) GetLimit(ctx context.Context, sender string) (int, time.Duration, error) {
	// Check cache first
	if val, ok := f.cache.Load(sender); ok {
		config := val.(RateLimitConfig)
		return config.Limit, time.Duration(config.Window) * time.Second, nil
	}

	// Fetch from MongoDB
	coll := f.client.Collection("rate_limits")
	var config RateLimitConfig
	err := coll.FindOne(ctx, bson.M{"sender": sender}).Decode(&config)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Return default if not found
			return f.defaultLimit, f.defaultWindow, nil
		}
		return 0, 0, err
	}

	// Cache the result (forever for now, or could add TTL)
	f.cache.Store(sender, config)

	return config.Limit, time.Duration(config.Window) * time.Second, nil
}
