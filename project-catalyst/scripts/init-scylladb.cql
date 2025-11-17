-- ScyllaDB Multi-Tenant Schema Initialization
-- High-throughput messaging and time-series data

-- Create keyspace with NetworkTopologyStrategy for multi-DC
CREATE KEYSPACE IF NOT EXISTS catalyst
    WITH replication = {
        'class': 'NetworkTopologyStrategy',
        'us-east': 3,
        'eu-west': 3,
        'ap-south': 3
    }
    AND durable_writes = true;

USE catalyst;

-- =======================
-- MESSAGES TABLE
-- =======================
-- Optimized for write-heavy workloads with tenant partitioning
CREATE TABLE IF NOT EXISTS messages (
    tenant_id uuid,
    message_id timeuuid,
    channel text,
    direction text, -- 'inbound' or 'outbound'

    -- Parties
    sender text,
    recipient text,

    -- Content
    content_type text,
    content text,
    media_url text,

    -- Status
    status text,
    delivered_at timestamp,
    read_at timestamp,

    -- Metadata
    metadata map<text, text>,
    error_code text,
    error_message text,

    -- Costs & billing
    cost decimal,
    currency text,

    -- Timestamps
    created_at timestamp,

    PRIMARY KEY ((tenant_id), message_id)
) WITH CLUSTERING ORDER BY (message_id DESC)
  AND default_time_to_live = 2592000  -- 30 days retention
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 1,
    'compaction_window_unit': 'DAYS'
  }
  AND gc_grace_seconds = 86400
  AND bloom_filter_fp_chance = 0.01
  AND comment = 'Message storage with 30-day TTL';

-- Index for querying by recipient
CREATE INDEX IF NOT EXISTS messages_by_recipient
    ON messages (recipient);

-- Index for querying by status
CREATE INDEX IF NOT EXISTS messages_by_status
    ON messages (status);

-- =======================
-- MESSAGES BY CHANNEL
-- =======================
-- Materialized view for channel-specific queries
CREATE MATERIALIZED VIEW IF NOT EXISTS messages_by_channel AS
    SELECT *
    FROM messages
    WHERE tenant_id IS NOT NULL
      AND message_id IS NOT NULL
      AND channel IS NOT NULL
    PRIMARY KEY ((tenant_id, channel), message_id)
    WITH CLUSTERING ORDER BY (message_id DESC);

-- =======================
-- DELIVERY RECEIPTS
-- =======================
CREATE TABLE IF NOT EXISTS delivery_receipts (
    tenant_id uuid,
    message_id timeuuid,
    receipt_timestamp timestamp,

    -- Receipt details
    status text,
    provider text,
    provider_message_id text,

    -- Error details (if any)
    error_code text,
    error_message text,

    -- Metadata
    metadata map<text, text>,

    PRIMARY KEY ((tenant_id), message_id, receipt_timestamp)
) WITH CLUSTERING ORDER BY (message_id DESC, receipt_timestamp DESC)
  AND default_time_to_live = 2592000  -- 30 days
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 1,
    'compaction_window_unit': 'DAYS'
  };

-- =======================
-- TIME-SERIES METRICS
-- =======================
-- Counter table for high-performance metrics aggregation
CREATE TABLE IF NOT EXISTS metrics (
    tenant_id uuid,
    metric_name text,
    dimensions map<text, text>,
    bucket timestamp,
    value counter,

    PRIMARY KEY ((tenant_id, metric_name), dimensions, bucket)
) WITH CLUSTERING ORDER BY (dimensions ASC, bucket DESC)
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 7,
    'compaction_window_unit': 'DAYS'
  }
  AND comment = 'Time-series metrics with counter columns';

-- =======================
-- MESSAGE EVENTS
-- =======================
-- Event sourcing table for message lifecycle
CREATE TABLE IF NOT EXISTS message_events (
    tenant_id uuid,
    message_id timeuuid,
    event_timestamp timestamp,

    -- Event details
    event_type text,  -- sent, delivered, read, failed, etc.
    event_data map<text, text>,

    -- Context
    triggered_by text,
    region text,

    PRIMARY KEY ((tenant_id), message_id, event_timestamp)
) WITH CLUSTERING ORDER BY (message_id DESC, event_timestamp DESC)
  AND default_time_to_live = 7776000  -- 90 days
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 7,
    'compaction_window_unit': 'DAYS'
  };

-- =======================
-- CONVERSATION THREADS
-- =======================
-- Optimized for chat-like workloads
CREATE TABLE IF NOT EXISTS conversations (
    tenant_id uuid,
    conversation_id uuid,
    participant text,
    last_message_at timestamp,

    -- Message reference
    last_message_id timeuuid,
    last_message_text text,

    -- Status
    unread_count int,
    archived boolean,

    -- Metadata
    metadata map<text, text>,

    PRIMARY KEY ((tenant_id, participant), conversation_id)
) WITH CLUSTERING ORDER BY (conversation_id DESC);

-- =======================
-- RATE LIMITING BUCKETS
-- =======================
-- Token bucket rate limiting
CREATE TABLE IF NOT EXISTS rate_limits (
    tenant_id uuid,
    resource text,
    window_start timestamp,
    tokens counter,

    PRIMARY KEY ((tenant_id, resource), window_start)
) WITH default_time_to_live = 3600  -- 1 hour
  AND comment = 'Token bucket rate limiting';

-- =======================
-- SESSION STORAGE
-- =======================
-- Fast session storage for user sessions
CREATE TABLE IF NOT EXISTS sessions (
    tenant_id uuid,
    session_id uuid,

    -- User info
    user_id uuid,
    user_email text,

    -- Session data
    session_data text,  -- JSON blob
    ip_address text,
    user_agent text,

    -- Timestamps
    created_at timestamp,
    expires_at timestamp,
    last_accessed_at timestamp,

    PRIMARY KEY ((tenant_id), session_id)
) WITH default_time_to_live = 86400  -- 24 hours
  AND comment = 'User session storage';

-- Index for user lookup
CREATE INDEX IF NOT EXISTS sessions_by_user
    ON sessions (user_id);

-- =======================
-- TENANT QUOTAS
-- =======================
-- Real-time quota tracking
CREATE TABLE IF NOT EXISTS tenant_quotas (
    tenant_id uuid,
    quota_type text,  -- messages_per_day, storage_gb, api_calls
    period timestamp,  -- Daily bucket
    usage counter,

    PRIMARY KEY ((tenant_id, quota_type), period)
) WITH CLUSTERING ORDER BY (period DESC)
  AND default_time_to_live = 2592000  -- 30 days
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 1,
    'compaction_window_unit': 'DAYS'
  };

-- =======================
-- CHANNEL STATISTICS
-- =======================
-- Per-channel performance metrics
CREATE TABLE IF NOT EXISTS channel_stats (
    tenant_id uuid,
    channel text,
    stat_type text,  -- success_rate, avg_latency, etc.
    hour_bucket timestamp,
    value counter,

    PRIMARY KEY ((tenant_id, channel), stat_type, hour_bucket)
) WITH CLUSTERING ORDER BY (stat_type ASC, hour_bucket DESC)
  AND default_time_to_live = 2592000;

-- =======================
-- PROVIDER HEALTH
-- =======================
-- Track provider performance and health
CREATE TABLE IF NOT EXISTS provider_health (
    provider text,
    region text,
    metric_timestamp timestamp,

    -- Health metrics
    success_rate decimal,
    avg_latency_ms int,
    error_rate decimal,

    -- Capacity
    current_tps int,
    max_tps int,

    -- Status
    status text,  -- healthy, degraded, down

    PRIMARY KEY ((provider, region), metric_timestamp)
) WITH CLUSTERING ORDER BY (metric_timestamp DESC)
  AND default_time_to_live = 604800  -- 7 days
  AND comment = 'Provider health monitoring';

-- =======================
-- ANALYTICS AGGREGATIONS
-- =======================
-- Pre-aggregated analytics for fast dashboards
CREATE TABLE IF NOT EXISTS analytics_hourly (
    tenant_id uuid,
    metric_name text,
    hour_bucket timestamp,

    -- Aggregations
    count bigint,
    sum decimal,
    avg decimal,
    min decimal,
    max decimal,

    -- Dimensions
    dimensions map<text, text>,

    PRIMARY KEY ((tenant_id, metric_name), hour_bucket)
) WITH CLUSTERING ORDER BY (hour_bucket DESC)
  AND default_time_to_live = 7776000  -- 90 days
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 1,
    'compaction_window_unit': 'DAYS'
  };

-- Daily aggregations
CREATE TABLE IF NOT EXISTS analytics_daily (
    tenant_id uuid,
    metric_name text,
    day_bucket timestamp,

    count bigint,
    sum decimal,
    avg decimal,
    min decimal,
    max decimal,
    dimensions map<text, text>,

    PRIMARY KEY ((tenant_id, metric_name), day_bucket)
) WITH CLUSTERING ORDER BY (day_bucket DESC)
  AND default_time_to_live = 31536000  -- 365 days
  AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 30,
    'compaction_window_unit': 'DAYS'
  };

-- =======================
-- AUDIT TRAIL
-- =======================
-- Immutable audit trail (complements YugabyteDB audit log)
CREATE TABLE IF NOT EXISTS audit_trail (
    tenant_id uuid,
    audit_id timeuuid,
    event_timestamp timestamp,

    -- Event details
    event_type text,
    resource_type text,
    resource_id text,
    action text,

    -- Actor
    user_id uuid,
    ip_address text,

    -- Data
    changes text,  -- JSON

    -- Blockchain reference
    blockchain_tx_hash text,
    blockchain_verified boolean,

    PRIMARY KEY ((tenant_id), audit_id)
) WITH CLUSTERING ORDER BY (audit_id DESC)
  AND comment = 'Immutable audit trail';

-- Index for blockchain verification queries
CREATE INDEX IF NOT EXISTS audit_trail_by_blockchain
    ON audit_trail (blockchain_tx_hash);

-- =======================
-- PERFORMANCE OPTIMIZATION
-- =======================

-- Enable speculative execution for low-latency reads
ALTER TABLE messages
    WITH speculative_retry = '99PERCENTILE';

ALTER TABLE delivery_receipts
    WITH speculative_retry = '99PERCENTILE';

ALTER TABLE sessions
    WITH speculative_retry = 'ALWAYS';

-- Optimize for SSD storage
ALTER TABLE messages
    WITH compression = {'sstable_compression': 'LZ4Compressor'};

ALTER TABLE message_events
    WITH compression = {'sstable_compression': 'LZ4Compressor'};

-- =======================
-- TENANT-SPECIFIC KEYSPACES
-- =======================
-- For enterprise tenants requiring dedicated keyspaces
-- These would be created dynamically via application

-- Example template:
-- CREATE KEYSPACE IF NOT EXISTS tenant_550e8400_e29b_41d4_a716_446655440000
--     WITH replication = {
--         'class': 'NetworkTopologyStrategy',
--         'us-east': 3,
--         'eu-west': 3
--     };
