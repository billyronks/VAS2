package yugabyte

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Client handles YugabyteDB connections with multi-tenant support
type Client struct {
	pools map[string]*pgxpool.Pool // tenant_id -> dedicated pool for enterprise
	shared *pgxpool.Pool            // shared pool for free/pro tiers
	config Config
}

// Config holds YugabyteDB configuration
type Config struct {
	// Connection
	Hosts              []string
	Port               int
	Username           string
	Password           string
	Database           string
	SSLMode            string
	ApplicationName    string

	// Connection Pool
	MinConns           int32
	MaxConns           int32
	MaxConnLifetime    time.Duration
	MaxConnIdleTime    time.Duration
	HealthCheckPeriod  time.Duration

	// Multi-Region
	PreferredRegion    string
	ReadReplicas       []string
	TopologyAware      bool

	// Performance
	StatementTimeout   time.Duration
	DefaultIsolation   string // SERIALIZABLE, REPEATABLE READ, READ COMMITTED
}

// TenantTier represents tenant subscription level
type TenantTier string

const (
	TierFree       TenantTier = "free"
	TierPro        TenantTier = "pro"
	TierEnterprise TenantTier = "enterprise"
)

// NewClient creates a new YugabyteDB client
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	// Create shared pool for free/pro tiers
	sharedPool, err := createPool(ctx, cfg, "shared")
	if err != nil {
		return nil, fmt.Errorf("failed to create shared pool: %w", err)
	}

	return &Client{
		pools:  make(map[string]*pgxpool.Pool),
		shared: sharedPool,
		config: cfg,
	}, nil
}

// GetPool returns appropriate connection pool for tenant
func (c *Client) GetPool(ctx context.Context, tenantID string, tier TenantTier) (*pgxpool.Pool, error) {
	// Enterprise tenants get dedicated pools
	if tier == TierEnterprise {
		pool, exists := c.pools[tenantID]
		if !exists {
			// Create dedicated pool for enterprise tenant
			newPool, err := c.createTenantPool(ctx, tenantID)
			if err != nil {
				return nil, fmt.Errorf("failed to create tenant pool: %w", err)
			}
			c.pools[tenantID] = newPool
			pool = newPool
		}
		return pool, nil
	}

	// Free/Pro tiers use shared pool with RLS
	return c.shared, nil
}

// createTenantPool creates a dedicated pool for enterprise tenant
func (c *Client) createTenantPool(ctx context.Context, tenantID string) (*pgxpool.Pool, error) {
	cfg := c.config
	cfg.ApplicationName = fmt.Sprintf("%s-tenant-%s", cfg.ApplicationName, tenantID[:8])

	// Enterprise tenants get more connections
	cfg.MinConns = 10
	cfg.MaxConns = 50

	return createPool(ctx, cfg, tenantID)
}

// createPool creates a connection pool
func createPool(ctx context.Context, cfg Config, identifier string) (*pgxpool.Pool, error) {
	// Build connection string with topology awareness
	connStr := buildConnString(cfg)

	poolConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Configure pool
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	// Configure connection settings
	poolConfig.ConnConfig.ConnectTimeout = 10 * time.Second
	poolConfig.ConnConfig.RuntimeParams["application_name"] = cfg.ApplicationName
	poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = fmt.Sprintf("%d", cfg.StatementTimeout.Milliseconds())
	poolConfig.ConnConfig.RuntimeParams["default_transaction_isolation"] = cfg.DefaultIsolation

	// Topology-aware routing (follower reads for replicas)
	if cfg.TopologyAware && cfg.PreferredRegion != "" {
		poolConfig.ConnConfig.RuntimeParams["yb_read_from_followers"] = "true"
		poolConfig.ConnConfig.RuntimeParams["topology_keys"] = cfg.PreferredRegion
	}

	// Create pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	// Verify connectivity
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// buildConnString constructs connection string from config
func buildConnString(cfg Config) string {
	host := cfg.Hosts[0]
	if len(cfg.Hosts) > 1 {
		// Load balance across multiple hosts
		host = fmt.Sprintf("%s,%s", cfg.Hosts[0], cfg.Hosts[1])
	}

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Username,
		cfg.Password,
		host,
		cfg.Port,
		cfg.Database,
		cfg.SSLMode,
	)
}

// Query executes a query with tenant context
func (c *Client) Query(ctx context.Context, tenantID string, tier TenantTier, query string, args ...interface{}) (pgx.Rows, error) {
	pool, err := c.GetPool(ctx, tenantID, tier)
	if err != nil {
		return nil, err
	}

	// Set tenant context for RLS
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	// Set tenant ID in session for RLS
	if _, err := conn.Exec(ctx, "SELECT set_config('app.current_tenant', $1, false)", tenantID); err != nil {
		return nil, fmt.Errorf("failed to set tenant context: %w", err)
	}

	return conn.Query(ctx, query, args...)
}

// Exec executes a command with tenant context
func (c *Client) Exec(ctx context.Context, tenantID string, tier TenantTier, query string, args ...interface{}) error {
	pool, err := c.GetPool(ctx, tenantID, tier)
	if err != nil {
		return err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT set_config('app.current_tenant', $1, false)", tenantID); err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	_, err = conn.Exec(ctx, query, args...)
	return err
}

// Transaction executes a function within a transaction
func (c *Client) Transaction(ctx context.Context, tenantID string, tier TenantTier, fn func(pgx.Tx) error) error {
	pool, err := c.GetPool(ctx, tenantID, tier)
	if err != nil {
		return err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	// Set tenant context
	if _, err := conn.Exec(ctx, "SELECT set_config('app.current_tenant', $1, false)", tenantID); err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	// Begin transaction
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Execute function
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction error: %w, rollback error: %v", err, rbErr)
		}
		return err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Stats returns pool statistics
func (c *Client) Stats() map[string]interface{} {
	stats := make(map[string]interface{})

	// Shared pool stats
	sharedStats := c.shared.Stat()
	stats["shared"] = map[string]interface{}{
		"acquire_count":          sharedStats.AcquireCount(),
		"acquired_conns":         sharedStats.AcquiredConns(),
		"canceled_acquire_count": sharedStats.CanceledAcquireCount(),
		"idle_conns":             sharedStats.IdleConns(),
		"max_conns":              sharedStats.MaxConns(),
		"total_conns":            sharedStats.TotalConns(),
	}

	// Enterprise tenant pool stats
	tenantStats := make(map[string]interface{})
	for tenantID, pool := range c.pools {
		pStats := pool.Stat()
		tenantStats[tenantID] = map[string]interface{}{
			"acquired_conns": pStats.AcquiredConns(),
			"idle_conns":     pStats.IdleConns(),
			"total_conns":    pStats.TotalConns(),
		}
	}
	stats["tenants"] = tenantStats

	return stats
}

// Close closes all connections
func (c *Client) Close() {
	c.shared.Close()
	for _, pool := range c.pools {
		pool.Close()
	}
}

// HealthCheck verifies database connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Check shared pool
	if err := c.shared.Ping(ctx); err != nil {
		return fmt.Errorf("shared pool unhealthy: %w", err)
	}

	// Check tenant pools
	for tenantID, pool := range c.pools {
		if err := pool.Ping(ctx); err != nil {
			return fmt.Errorf("tenant pool %s unhealthy: %w", tenantID, err)
		}
	}

	return nil
}

// MultiRegionWrite writes to multiple regions for geo-distribution
func (c *Client) MultiRegionWrite(ctx context.Context, tenantID string, tier TenantTier, query string, args ...interface{}) error {
	// Primary write
	if err := c.Exec(ctx, tenantID, tier, query, args...); err != nil {
		return fmt.Errorf("primary write failed: %w", err)
	}

	// Synchronous replication is handled by YugabyteDB's Raft protocol
	// No additional action needed - YugabyteDB ensures consistency

	return nil
}

// FollowerRead reads from follower replica for better performance
func (c *Client) FollowerRead(ctx context.Context, tenantID string, tier TenantTier, query string, args ...interface{}) (pgx.Rows, error) {
	pool, err := c.GetPool(ctx, tenantID, tier)
	if err != nil {
		return nil, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	// Enable follower reads for this query
	if _, err := conn.Exec(ctx, "SET yb_read_from_followers = true"); err != nil {
		return nil, fmt.Errorf("failed to enable follower reads: %w", err)
	}

	if _, err := conn.Exec(ctx, "SELECT set_config('app.current_tenant', $1, false)", tenantID); err != nil {
		return nil, fmt.Errorf("failed to set tenant context: %w", err)
	}

	return conn.Query(ctx, query, args...)
}

// CreateTenant creates a new tenant with appropriate isolation
func (c *Client) CreateTenant(ctx context.Context, tenantID string, tier TenantTier, region string) error {
	pool := c.shared

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert tenant record
	_, err = tx.Exec(ctx, `
		INSERT INTO tenants (tenant_id, tier, region, created_at)
		VALUES ($1, $2, $3, NOW())
	`, tenantID, tier, region)
	if err != nil {
		return fmt.Errorf("failed to insert tenant: %w", err)
	}

	// For enterprise tenants, create dedicated schema
	if tier == TierEnterprise {
		schemaName := fmt.Sprintf("tenant_%s", tenantID)

		// Create schema
		_, err = tx.Exec(ctx, fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName))
		if err != nil {
			return fmt.Errorf("failed to create schema: %w", err)
		}

		// Create tenant-specific tables in dedicated schema
		// (Migrations would handle this in production)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
