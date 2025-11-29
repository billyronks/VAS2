package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache provides a high-performance caching layer using Redis
type RedisCache struct {
	client *redis.Client
	prefix string
	ttl    time.Duration
}

// Config holds Redis configuration
type Config struct {
	URL             string
	Prefix          string
	DefaultTTL      time.Duration
	MaxRetries      int
	PoolSize        int
	MinIdleConns    int
	ConnMaxIdleTime time.Duration
}

// New creates a new Redis cache instance
func New(cfg Config) (*RedisCache, error) {
	opts, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	// Configure connection pool
	opts.MaxRetries = cfg.MaxRetries
	opts.PoolSize = cfg.PoolSize
	opts.MinIdleConns = cfg.MinIdleConns
	opts.ConnMaxIdleTime = cfg.ConnMaxIdleTime

	client := redis.NewClient(opts)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisCache{
		client: client,
		prefix: cfg.Prefix,
		ttl:    cfg.DefaultTTL,
	}, nil
}

// Get retrieves a value from cache and unmarshals it into v
func (c *RedisCache) Get(ctx context.Context, key string, v interface{}) error {
	fullKey := c.prefixedKey(key)

	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("failed to get from cache: %w", err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal cached value: %w", err)
	}

	return nil
}

// Set stores a value in cache with the default TTL
func (c *RedisCache) Set(ctx context.Context, key string, v interface{}) error {
	return c.SetWithTTL(ctx, key, v, c.ttl)
}

// SetWithTTL stores a value in cache with a custom TTL
func (c *RedisCache) SetWithTTL(ctx context.Context, key string, v interface{}, ttl time.Duration) error {
	fullKey := c.prefixedKey(key)

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if err := c.client.Set(ctx, fullKey, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set in cache: %w", err)
	}

	return nil
}

// Delete removes a value from cache
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	fullKey := c.prefixedKey(key)

	if err := c.client.Del(ctx, fullKey).Err(); err != nil {
		return fmt.Errorf("failed to delete from cache: %w", err)
	}

	return nil
}

// DeletePattern removes all keys matching a pattern
func (c *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	fullPattern := c.prefixedKey(pattern)

	iter := c.client.Scan(ctx, 0, fullPattern, 0).Iterator()
	keys := []string{}

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("failed to scan keys: %w", err)
	}

	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("failed to delete keys: %w", err)
		}
	}

	return nil
}

// Exists checks if a key exists in cache
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	fullKey := c.prefixedKey(key)

	n, err := c.client.Exists(ctx, fullKey).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}

	return n > 0, nil
}

// Increment atomically increments a counter
func (c *RedisCache) Increment(ctx context.Context, key string) (int64, error) {
	fullKey := c.prefixedKey(key)

	val, err := c.client.Incr(ctx, fullKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment: %w", err)
	}

	return val, nil
}

// IncrementBy atomically increments a counter by a specific amount
func (c *RedisCache) IncrementBy(ctx context.Context, key string, amount int64) (int64, error) {
	fullKey := c.prefixedKey(key)

	val, err := c.client.IncrBy(ctx, fullKey, amount).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment by: %w", err)
	}

	return val, nil
}

// Expire sets a TTL on an existing key
func (c *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	fullKey := c.prefixedKey(key)

	if err := c.client.Expire(ctx, fullKey, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set expiration: %w", err)
	}

	return nil
}

// TTL returns the remaining TTL for a key
func (c *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	fullKey := c.prefixedKey(key)

	ttl, err := c.client.TTL(ctx, fullKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL: %w", err)
	}

	return ttl, nil
}

// GetSet atomically sets a new value and returns the old value
func (c *RedisCache) GetSet(ctx context.Context, key string, v interface{}) ([]byte, error) {
	fullKey := c.prefixedKey(key)

	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal value: %w", err)
	}

	oldData, err := c.client.GetSet(ctx, fullKey, data).Bytes()
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to getset: %w", err)
	}

	return oldData, nil
}

// SetNX sets a value only if the key doesn't exist (distributed lock)
func (c *RedisCache) SetNX(ctx context.Context, key string, v interface{}, ttl time.Duration) (bool, error) {
	fullKey := c.prefixedKey(key)

	data, err := json.Marshal(v)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}

	set, err := c.client.SetNX(ctx, fullKey, data, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to setnx: %w", err)
	}

	return set, nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// Ping checks if Redis is reachable
func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// FlushDB clears all keys (use with caution!)
func (c *RedisCache) FlushDB(ctx context.Context) error {
	return c.client.FlushDB(ctx).Err()
}

// prefixedKey adds the configured prefix to a key
func (c *RedisCache) prefixedKey(key string) string {
	if c.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", c.prefix, key)
}

// Pipeline operations for batch updates
type Pipeline struct {
	pipe   redis.Pipeliner
	prefix string
}

// Pipeline creates a new pipeline for batch operations
func (c *RedisCache) Pipeline() *Pipeline {
	return &Pipeline{
		pipe:   c.client.Pipeline(),
		prefix: c.prefix,
	}
}

// prefixedKey adds the configured prefix to a key
func (p *Pipeline) prefixedKey(key string) string {
	if p.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", p.prefix, key)
}

// Set adds a set operation to the pipeline
func (p *Pipeline) Set(ctx context.Context, key string, v interface{}, ttl time.Duration) error {
	fullKey := p.prefixedKey(key)
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	p.pipe.Set(ctx, fullKey, data, ttl)
	return nil
}

// Exec executes all pipelined commands
func (p *Pipeline) Exec(ctx context.Context) error {
	_, err := p.pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute pipeline: %w", err)
	}
	return nil
}

// Errors
var (
	ErrCacheMiss = fmt.Errorf("cache miss")
)
