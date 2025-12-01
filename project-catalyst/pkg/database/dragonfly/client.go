package dragonfly

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client handles Dragonflydb connections (25x faster than Redis)
type Client struct {
	client redis.UniversalClient
	config Config
}

// Config holds Dragonflydb configuration
type Config struct {
	// Connection
	Addrs    []string
	Password string
	DB       int

	// Cluster mode
	ClusterMode bool

	// Connection Pool
	PoolSize        int
	MinIdleConns    int
	MaxRetries      int
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	PoolTimeout     time.Duration
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration

	// Multi-tenant
	KeyPrefix  string
	DefaultTTL time.Duration

	// Performance
	MaxPipeline    int
	PipelineWindow time.Duration
}

// NewClient creates a new Dragonflydb client
func NewClient(cfg Config) (*Client, error) {
	var client redis.UniversalClient

	if cfg.ClusterMode && len(cfg.Addrs) > 1 {
		// Cluster mode for multi-node setup
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:           cfg.Addrs,
			Password:        cfg.Password,
			PoolSize:        cfg.PoolSize,
			MinIdleConns:    cfg.MinIdleConns,
			MaxRetries:      cfg.MaxRetries,
			DialTimeout:     cfg.DialTimeout,
			ReadTimeout:     cfg.ReadTimeout,
			WriteTimeout:    cfg.WriteTimeout,
			PoolTimeout:     cfg.PoolTimeout,
			ConnMaxIdleTime: cfg.ConnMaxIdleTime,
			ConnMaxLifetime: cfg.ConnMaxLifetime,
		})
	} else {
		// Single node or failover mode
		client = redis.NewClient(&redis.Options{
			Addr:            cfg.Addrs[0],
			Password:        cfg.Password,
			DB:              cfg.DB,
			PoolSize:        cfg.PoolSize,
			MinIdleConns:    cfg.MinIdleConns,
			MaxRetries:      cfg.MaxRetries,
			DialTimeout:     cfg.DialTimeout,
			ReadTimeout:     cfg.ReadTimeout,
			WriteTimeout:    cfg.WriteTimeout,
			PoolTimeout:     cfg.PoolTimeout,
			ConnMaxIdleTime: cfg.ConnMaxIdleTime,
			ConnMaxLifetime: cfg.ConnMaxLifetime,
		})
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Dragonflydb: %w", err)
	}

	return &Client{
		client: client,
		config: cfg,
	}, nil
}

// tenantKey creates a tenant-scoped key
func (c *Client) tenantKey(tenantID, key string) string {
	if c.config.KeyPrefix != "" {
		return fmt.Sprintf("%s:tenant:%s:%s", c.config.KeyPrefix, tenantID, key)
	}
	return fmt.Sprintf("tenant:%s:%s", tenantID, key)
}

// Set stores a value with tenant isolation
func (c *Client) Set(ctx context.Context, tenantID, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if ttl == 0 {
		ttl = c.config.DefaultTTL
	}

	fullKey := c.tenantKey(tenantID, key)
	if err := c.client.Set(ctx, fullKey, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set key: %w", err)
	}

	return nil
}

// Get retrieves a value with tenant isolation
func (c *Client) Get(ctx context.Context, tenantID, key string, dest interface{}) error {
	fullKey := c.tenantKey(tenantID, key)

	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("failed to get key: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return nil
}

// Delete removes a key
func (c *Client) Delete(ctx context.Context, tenantID, key string) error {
	fullKey := c.tenantKey(tenantID, key)
	return c.client.Del(ctx, fullKey).Err()
}

// DeletePattern removes all keys matching pattern
func (c *Client) DeletePattern(ctx context.Context, tenantID, pattern string) error {
	fullPattern := c.tenantKey(tenantID, pattern)

	var cursor uint64
	var keys []string

	// Scan for matching keys
	for {
		var scanKeys []string
		var err error

		scanKeys, cursor, err = c.client.Scan(ctx, cursor, fullPattern, 100).Result()
		if err != nil {
			return fmt.Errorf("failed to scan keys: %w", err)
		}

		keys = append(keys, scanKeys...)

		if cursor == 0 {
			break
		}
	}

	// Delete in batches
	if len(keys) > 0 {
		pipe := c.client.Pipeline()
		for _, key := range keys {
			pipe.Del(ctx, key)
		}

		if _, err := pipe.Exec(ctx); err != nil {
			return fmt.Errorf("failed to delete keys: %w", err)
		}
	}

	return nil
}

// Increment atomically increments a counter
func (c *Client) Increment(ctx context.Context, tenantID, key string) (int64, error) {
	fullKey := c.tenantKey(tenantID, key)
	val, err := c.client.Incr(ctx, fullKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment: %w", err)
	}
	return val, nil
}

// IncrementBy atomically increments by amount
func (c *Client) IncrementBy(ctx context.Context, tenantID, key string, amount int64) (int64, error) {
	fullKey := c.tenantKey(tenantID, key)
	val, err := c.client.IncrBy(ctx, fullKey, amount).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment by: %w", err)
	}
	return val, nil
}

// Expire sets a timeout on key
func (c *Client) Expire(ctx context.Context, tenantID, key string, ttl time.Duration) (bool, error) {
	fullKey := c.tenantKey(tenantID, key)
	val, err := c.client.Expire(ctx, fullKey, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to expire: %w", err)
	}
	return val, nil
}

// IncrementWithExpire atomically increments a counter and sets expiry if it's new
func (c *Client) IncrementWithExpire(ctx context.Context, tenantID, key string, ttl time.Duration) (int64, error) {
	fullKey := c.tenantKey(tenantID, key)
	script := `
		local current = redis.call("incr", KEYS[1])
		if current == 1 then
			redis.call("expire", KEYS[1], ARGV[1])
		end
		return current
	`
	val, err := c.client.Eval(ctx, script, []string{fullKey}, int64(ttl.Seconds())).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment with expire: %w", err)
	}

	// Redis Eval returns interface{}, need to cast
	if v, ok := val.(int64); ok {
		return v, nil
	}
	return 0, fmt.Errorf("unexpected return type from eval")
}

// SetNX sets a value only if it doesn't exist (distributed lock)
func (c *Client) SetNX(ctx context.Context, tenantID, key string, value interface{}, ttl time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}

	fullKey := c.tenantKey(tenantID, key)
	set, err := c.client.SetNX(ctx, fullKey, data, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to setnx: %w", err)
	}

	return set, nil
}

// Lock acquires a distributed lock
func (c *Client) Lock(ctx context.Context, tenantID, resource string, ttl time.Duration) (*Lock, error) {
	lockID := fmt.Sprintf("%d", time.Now().UnixNano())
	key := fmt.Sprintf("lock:%s", resource)

	acquired, err := c.SetNX(ctx, tenantID, key, lockID, ttl)
	if err != nil {
		return nil, err
	}

	if !acquired {
		return nil, ErrLockNotAcquired
	}

	return &Lock{
		client:   c,
		tenantID: tenantID,
		key:      key,
		lockID:   lockID,
		ttl:      ttl,
	}, nil
}

// Lock represents a distributed lock
type Lock struct {
	client   *Client
	tenantID string
	key      string
	lockID   string
	ttl      time.Duration
}

// Unlock releases the lock
func (l *Lock) Unlock(ctx context.Context) error {
	// Lua script for atomic unlock
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	fullKey := l.client.tenantKey(l.tenantID, l.key)
	result, err := l.client.client.Eval(ctx, script, []string{fullKey}, l.lockID).Result()
	if err != nil {
		return fmt.Errorf("failed to unlock: %w", err)
	}

	if result == int64(0) {
		return ErrLockNotHeld
	}

	return nil
}

// Extend extends the lock TTL
func (l *Lock) Extend(ctx context.Context, extension time.Duration) error {
	fullKey := l.client.tenantKey(l.tenantID, l.key)
	l.ttl += extension
	return l.client.client.Expire(ctx, fullKey, l.ttl).Err()
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	client *Client
}

// NewRateLimiter creates a rate limiter
func (c *Client) NewRateLimiter() *RateLimiter {
	return &RateLimiter{client: c}
}

// Allow checks if request is allowed (token bucket algorithm)
func (r *RateLimiter) Allow(ctx context.Context, tenantID, resource string, limit int64, window time.Duration) (bool, error) {
	key := fmt.Sprintf("ratelimit:%s", resource)
	fullKey := r.client.tenantKey(tenantID, key)

	// Lua script for atomic rate limiting
	script := `
		local current = redis.call('get', KEYS[1])
		if current and tonumber(current) >= tonumber(ARGV[1]) then
			return 0
		end
		local count = redis.call('incr', KEYS[1])
		if count == 1 then
			redis.call('expire', KEYS[1], ARGV[2])
		end
		return 1
	`

	result, err := r.client.client.Eval(
		ctx,
		script,
		[]string{fullKey},
		limit,
		int64(window.Seconds()),
	).Result()

	if err != nil {
		return false, fmt.Errorf("failed to check rate limit: %w", err)
	}

	return result == int64(1), nil
}

// Pipeline for batch operations
type Pipeline struct {
	pipe     redis.Pipeliner
	client   *Client
	tenantID string
}

// Pipeline creates a new pipeline for batch operations
func (c *Client) Pipeline(tenantID string) *Pipeline {
	return &Pipeline{
		pipe:     c.client.Pipeline(),
		client:   c,
		tenantID: tenantID,
	}
}

// Set adds a set operation to pipeline
func (p *Pipeline) Set(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	fullKey := p.client.tenantKey(p.tenantID, key)
	p.pipe.Set(context.Background(), fullKey, data, ttl)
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

// Stats returns client statistics
func (c *Client) Stats() map[string]interface{} {
	stats := c.client.PoolStats()

	return map[string]interface{}{
		"hits":        stats.Hits,
		"misses":      stats.Misses,
		"timeouts":    stats.Timeouts,
		"total_conns": stats.TotalConns,
		"idle_conns":  stats.IdleConns,
		"stale_conns": stats.StaleConns,
	}
}

// HealthCheck verifies Dragonflydb connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// FlushTenant removes all data for a tenant
func (c *Client) FlushTenant(ctx context.Context, tenantID string) error {
	return c.DeletePattern(ctx, tenantID, "*")
}

// GetTenantKeys returns all keys for a tenant
func (c *Client) GetTenantKeys(ctx context.Context, tenantID string) ([]string, error) {
	pattern := c.tenantKey(tenantID, "*")

	var cursor uint64
	var keys []string

	for {
		var scanKeys []string
		var err error

		scanKeys, cursor, err = c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, fmt.Errorf("failed to scan keys: %w", err)
		}

		// Strip tenant prefix from keys
		prefix := c.tenantKey(tenantID, "")
		for _, key := range scanKeys {
			if len(key) > len(prefix) {
				keys = append(keys, key[len(prefix):])
			}
		}

		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

// Close closes the client
func (c *Client) Close() error {
	return c.client.Close()
}

// Errors
var (
	ErrCacheMiss       = fmt.Errorf("cache miss")
	ErrLockNotAcquired = fmt.Errorf("lock not acquired")
	ErrLockNotHeld     = fmt.Errorf("lock not held")
)

// SessionStore for user sessions
type SessionStore struct {
	client *Client
}

// NewSessionStore creates a session store
func (c *Client) NewSessionStore() *SessionStore {
	return &SessionStore{client: c}
}

// CreateSession creates a new session
func (s *SessionStore) CreateSession(ctx context.Context, tenantID, userID, sessionID string, data interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("session:%s:%s", userID, sessionID)
	return s.client.Set(ctx, tenantID, key, data, ttl)
}

// GetSession retrieves a session
func (s *SessionStore) GetSession(ctx context.Context, tenantID, userID, sessionID string, dest interface{}) error {
	key := fmt.Sprintf("session:%s:%s", userID, sessionID)
	return s.client.Get(ctx, tenantID, key, dest)
}

// DeleteSession removes a session
func (s *SessionStore) DeleteSession(ctx context.Context, tenantID, userID, sessionID string) error {
	key := fmt.Sprintf("session:%s:%s", userID, sessionID)
	return s.client.Delete(ctx, tenantID, key)
}

// ExtendSession extends session TTL
func (s *SessionStore) ExtendSession(ctx context.Context, tenantID, userID, sessionID string, extension time.Duration) error {
	key := fmt.Sprintf("session:%s:%s", userID, sessionID)
	fullKey := s.client.tenantKey(tenantID, key)
	return s.client.client.Expire(ctx, fullKey, extension).Err()
}
