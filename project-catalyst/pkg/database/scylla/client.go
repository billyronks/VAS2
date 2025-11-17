package scylla

import (
	"context"
	"fmt"
	"time"

	"github.com/gocql/gocql"
)

// Client handles ScyllaDB connections for high-throughput messaging
type Client struct {
	session *gocql.Session
	config  Config
}

// Config holds ScyllaDB configuration
type Config struct {
	// Cluster
	Hosts              []string
	Port               int
	Keyspace           string
	Consistency        gocql.Consistency
	LocalDC            string

	// Connection Pool
	NumConns           int
	SocketKeepalive    time.Duration
	ConnectTimeout     time.Duration
	Timeout            time.Duration

	// Authentication
	Username           string
	Password           string

	// Performance
	PageSize           int
	MaxWaitSchemaAgreement time.Duration

	// Multi-DC
	DataCenters        []string
	ReplicationFactor  int
}

// NewClient creates a new ScyllaDB client
func NewClient(cfg Config) (*Client, error) {
	cluster := gocql.NewCluster(cfg.Hosts...)
	cluster.Port = cfg.Port
	cluster.Keyspace = cfg.Keyspace
	cluster.Consistency = cfg.Consistency
	cluster.NumConns = cfg.NumConns
	cluster.SocketKeepalive = cfg.SocketKeepalive
	cluster.ConnectTimeout = cfg.ConnectTimeout
	cluster.Timeout = cfg.Timeout
	cluster.PageSize = cfg.PageSize
	cluster.MaxWaitSchemaAgreement = cfg.MaxWaitSchemaAgreement

	// Authentication
	if cfg.Username != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{
			Username: cfg.Username,
			Password: cfg.Password,
		}
	}

	// Datacenter-aware routing
	if cfg.LocalDC != "" {
		cluster.PoolConfig.HostSelectionPolicy = gocql.DCAwareRoundRobinPolicy(cfg.LocalDC)
	}

	// Retry policy for resilience
	cluster.RetryPolicy = &gocql.ExponentialBackoffRetryPolicy{
		NumRetries: 3,
		Min:        100 * time.Millisecond,
		Max:        10 * time.Second,
	}

	// Create session
	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &Client{
		session: session,
		config:  cfg,
	}, nil
}

// Message represents a message in ScyllaDB
type Message struct {
	TenantID   gocql.UUID
	MessageID  gocql.UUID
	Channel    string
	Sender     string
	Recipient  string
	Content    string
	Metadata   map[string]string
	CreatedAt  time.Time
	Status     string
	DeliveredAt *time.Time
}

// InsertMessage inserts a message with tenant partitioning
func (c *Client) InsertMessage(ctx context.Context, msg *Message) error {
	query := `
		INSERT INTO messages (
			tenant_id, message_id, channel, sender, recipient,
			content, metadata, created_at, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		USING TTL ?
	`

	// 30-day TTL for message retention
	ttl := 30 * 24 * 60 * 60 // seconds

	err := c.session.Query(query,
		msg.TenantID,
		msg.MessageID,
		msg.Channel,
		msg.Sender,
		msg.Recipient,
		msg.Content,
		msg.Metadata,
		msg.CreatedAt,
		msg.Status,
		ttl,
	).WithContext(ctx).Exec()

	if err != nil {
		return fmt.Errorf("failed to insert message: %w", err)
	}

	return nil
}

// GetMessages retrieves messages for a tenant
func (c *Client) GetMessages(ctx context.Context, tenantID gocql.UUID, limit int) ([]*Message, error) {
	query := `
		SELECT tenant_id, message_id, channel, sender, recipient,
		       content, metadata, created_at, status, delivered_at
		FROM messages
		WHERE tenant_id = ?
		ORDER BY message_id DESC
		LIMIT ?
	`

	iter := c.session.Query(query, tenantID, limit).WithContext(ctx).Iter()

	var messages []*Message
	var msg Message

	for iter.Scan(
		&msg.TenantID,
		&msg.MessageID,
		&msg.Channel,
		&msg.Sender,
		&msg.Recipient,
		&msg.Content,
		&msg.Metadata,
		&msg.CreatedAt,
		&msg.Status,
		&msg.DeliveredAt,
	) {
		messages = append(messages, &msg)
		msg = Message{} // Reset for next iteration
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("failed to iterate messages: %w", err)
	}

	return messages, nil
}

// UpdateMessageStatus updates message delivery status
func (c *Client) UpdateMessageStatus(ctx context.Context, tenantID, messageID gocql.UUID, status string, deliveredAt time.Time) error {
	query := `
		UPDATE messages
		SET status = ?, delivered_at = ?
		WHERE tenant_id = ? AND message_id = ?
	`

	err := c.session.Query(query, status, deliveredAt, tenantID, messageID).
		WithContext(ctx).
		Exec()

	if err != nil {
		return fmt.Errorf("failed to update message status: %w", err)
	}

	return nil
}

// IncrementMetric increments a counter metric
func (c *Client) IncrementMetric(ctx context.Context, tenantID gocql.UUID, metricName string, bucket time.Time, value int64) error {
	query := `
		UPDATE metrics
		SET value = value + ?
		WHERE tenant_id = ? AND metric_name = ? AND bucket = ?
	`

	err := c.session.Query(query, value, tenantID, metricName, bucket).
		WithContext(ctx).
		Exec()

	if err != nil {
		return fmt.Errorf("failed to increment metric: %w", err)
	}

	return nil
}

// GetMetrics retrieves metrics for a time range
func (c *Client) GetMetrics(ctx context.Context, tenantID gocql.UUID, metricName string, start, end time.Time) (map[time.Time]int64, error) {
	query := `
		SELECT bucket, value
		FROM metrics
		WHERE tenant_id = ? AND metric_name = ? AND bucket >= ? AND bucket <= ?
	`

	iter := c.session.Query(query, tenantID, metricName, start, end).WithContext(ctx).Iter()

	metrics := make(map[time.Time]int64)
	var bucket time.Time
	var value int64

	for iter.Scan(&bucket, &value) {
		metrics[bucket] = value
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("failed to iterate metrics: %w", err)
	}

	return metrics, nil
}

// BatchInsert performs batch insert for high throughput
func (c *Client) BatchInsert(ctx context.Context, messages []*Message) error {
	batch := c.session.NewBatch(gocql.UnloggedBatch)
	batch.WithContext(ctx)

	query := `
		INSERT INTO messages (
			tenant_id, message_id, channel, sender, recipient,
			content, metadata, created_at, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		USING TTL 2592000
	`

	for _, msg := range messages {
		batch.Query(query,
			msg.TenantID,
			msg.MessageID,
			msg.Channel,
			msg.Sender,
			msg.Recipient,
			msg.Content,
			msg.Metadata,
			msg.CreatedAt,
			msg.Status,
		)
	}

	if err := c.session.ExecuteBatch(batch); err != nil {
		return fmt.Errorf("failed to execute batch: %w", err)
	}

	return nil
}

// CreateKeyspace creates a keyspace with multi-DC replication
func (c *Client) CreateKeyspace(keyspace string, replicationFactor int, dataCenters []string) error {
	// Build replication strategy
	replicationMap := make(map[string]int)
	for _, dc := range dataCenters {
		replicationMap[dc] = replicationFactor
	}

	// Convert to CQL format
	replicationStr := "{'class': 'NetworkTopologyStrategy'"
	for dc, rf := range replicationMap {
		replicationStr += fmt.Sprintf(", '%s': %d", dc, rf)
	}
	replicationStr += "}"

	query := fmt.Sprintf(`
		CREATE KEYSPACE IF NOT EXISTS %s
		WITH replication = %s
		AND durable_writes = true
	`, keyspace, replicationStr)

	if err := c.session.Query(query).Exec(); err != nil {
		return fmt.Errorf("failed to create keyspace: %w", err)
	}

	return nil
}

// CreateTables creates tables with optimal schema
func (c *Client) CreateTables() error {
	queries := []string{
		// Messages table with tenant partitioning
		`CREATE TABLE IF NOT EXISTS messages (
			tenant_id uuid,
			message_id timeuuid,
			channel text,
			sender text,
			recipient text,
			content text,
			metadata map<text, text>,
			created_at timestamp,
			status text,
			delivered_at timestamp,
			PRIMARY KEY ((tenant_id), message_id)
		) WITH CLUSTERING ORDER BY (message_id DESC)
		  AND default_time_to_live = 2592000
		  AND compaction = {
			'class': 'TimeWindowCompactionStrategy',
			'compaction_window_size': 1,
			'compaction_window_unit': 'DAYS'
		  }`,

		// Metrics table for time-series data
		`CREATE TABLE IF NOT EXISTS metrics (
			tenant_id uuid,
			metric_name text,
			bucket timestamp,
			value counter,
			PRIMARY KEY ((tenant_id, metric_name), bucket)
		) WITH CLUSTERING ORDER BY (bucket DESC)
		  AND compaction = {
			'class': 'TimeWindowCompactionStrategy',
			'compaction_window_size': 7,
			'compaction_window_unit': 'DAYS'
		  }`,

		// Delivery receipts table
		`CREATE TABLE IF NOT EXISTS delivery_receipts (
			tenant_id uuid,
			message_id timeuuid,
			status text,
			timestamp timestamp,
			error_code text,
			error_message text,
			PRIMARY KEY ((tenant_id), message_id, timestamp)
		) WITH CLUSTERING ORDER BY (message_id DESC, timestamp DESC)
		  AND default_time_to_live = 2592000`,
	}

	for _, query := range queries {
		if err := c.session.Query(query).Exec(); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

// HealthCheck verifies ScyllaDB connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	query := "SELECT now() FROM system.local"

	var timestamp time.Time
	err := c.session.Query(query).WithContext(ctx).Scan(&timestamp)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// Stats returns session statistics
func (c *Client) Stats() map[string]interface{} {
	metrics := c.session.Metrics()

	return map[string]interface{}{
		"queries_total":     metrics.Queries.Total(),
		"queries_failed":    metrics.Queries.Failed(),
		"queries_latency":   metrics.Queries.Latency().String(),
		"connections_open":  metrics.Connections.Open(),
		"connections_closed": metrics.Connections.Closed(),
	}
}

// Close closes the session
func (c *Client) Close() {
	c.session.Close()
}

// PreparedStatement cache for better performance
type PreparedStatementCache struct {
	session *gocql.Session
	cache   map[string]*gocql.Query
}

// NewPreparedStatementCache creates a statement cache
func (c *Client) NewPreparedStatementCache() *PreparedStatementCache {
	return &PreparedStatementCache{
		session: c.session,
		cache:   make(map[string]*gocql.Query),
	}
}

// Get retrieves or prepares a statement
func (p *PreparedStatementCache) Get(query string) *gocql.Query {
	if stmt, exists := p.cache[query]; exists {
		return stmt
	}

	stmt := p.session.Query(query)
	p.cache[query] = stmt
	return stmt
}
