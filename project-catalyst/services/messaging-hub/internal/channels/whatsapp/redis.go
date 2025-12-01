package whatsapp

import (
	"context"
	"fmt"
	"time"

	"github.com/project-catalyst/pkg/database/dragonfly"
)

// RedisClient interface for Redis operations
type RedisClient interface {
	Pipeline(tenantID string) *dragonfly.Pipeline
	NewRateLimiter() *dragonfly.RateLimiter
}

// RateLimit checks if the request is allowed using Redis rate limiter
func (c *Client) RateLimit(ctx context.Context, tenantID string, limit int64, window time.Duration) (bool, error) {
	if c.redisClient == nil {
		return true, nil // If no Redis client, allow request (or fail open)
	}
	limiter := c.redisClient.NewRateLimiter()
	return limiter.Allow(ctx, tenantID, "whatsapp_send", limit, window)
}

// TrackMessageStatus tracks message status using Redis pipeline
func (c *Client) TrackMessageStatus(ctx context.Context, tenantID, messageID, status string) error {
	if c.redisClient == nil {
		return nil
	}

	pipe := c.redisClient.Pipeline(tenantID)

	// Store status
	key := fmt.Sprintf("message:%s:status", messageID)
	if err := pipe.Set(key, status, 24*time.Hour); err != nil {
		return err
	}

	// Add to history (example of batching)
	historyKey := fmt.Sprintf("message:%s:history", messageID)
	// In a real scenario, we might append to a list, but here we just set a value for demo
	if err := pipe.Set(historyKey, status, 24*time.Hour); err != nil {
		return err
	}

	return pipe.Exec(ctx)
}
