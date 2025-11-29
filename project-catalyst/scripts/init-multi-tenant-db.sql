-- Multi-Tenant Database Initialization for YugabyteDB
-- This script initializes the schema for multi-tenant, geo-distributed deployment

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "btree_gin";
CREATE EXTENSION IF NOT EXISTS "btree_gist";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";

-- Create schemas for different data domains
CREATE SCHEMA IF NOT EXISTS tenants;
CREATE SCHEMA IF NOT EXISTS messaging;
CREATE SCHEMA IF NOT EXISTS analytics;
CREATE SCHEMA IF NOT EXISTS compliance;
CREATE SCHEMA IF NOT EXISTS config;

-- =======================
-- TENANT MANAGEMENT
-- =======================

CREATE TABLE IF NOT EXISTS tenants.tenants (
    tenant_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    tier TEXT NOT NULL CHECK (tier IN ('free', 'pro', 'enterprise')),
    region TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),

    -- Quotas
    max_messages_per_day BIGINT DEFAULT 1000,
    max_storage_gb INT DEFAULT 10,
    max_api_calls_per_min INT DEFAULT 100,
    max_concurrent_connections INT DEFAULT 10,

    -- Database isolation
    isolation_level TEXT DEFAULT 'shared' CHECK (isolation_level IN ('shared', 'schema', 'database')),
    dedicated_schema TEXT,

    -- Multi-region settings
    preferred_region TEXT,
    data_residency_regions TEXT[] DEFAULT ARRAY['us-east'],

    -- Metadata
    settings JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
) SPLIT INTO 16 TABLETS;

-- Indexes for tenant lookups
CREATE INDEX idx_tenants_slug ON tenants.tenants(slug);
CREATE INDEX idx_tenants_tier ON tenants.tenants(tier);
CREATE INDEX idx_tenants_region ON tenants.tenants(region);
CREATE INDEX idx_tenants_status ON tenants.tenants(status) WHERE status = 'active';

-- =======================
-- USER MANAGEMENT
-- =======================

CREATE TABLE IF NOT EXISTS tenants.users (
    user_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants.tenants(tenant_id),
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'operator', 'developer', 'viewer')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'locked')),

    -- Authentication
    last_login_at TIMESTAMPTZ,
    login_count INT DEFAULT 0,
    failed_login_attempts INT DEFAULT 0,
    locked_until TIMESTAMPTZ,

    -- Security
    mfa_enabled BOOLEAN DEFAULT false,
    mfa_secret TEXT,

    -- Metadata
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(tenant_id, email)
) PARTITION BY HASH (tenant_id);

CREATE INDEX idx_users_tenant ON tenants.users(tenant_id);
CREATE INDEX idx_users_email ON tenants.users(email);

-- =======================
-- API KEYS
-- =======================

CREATE TABLE IF NOT EXISTS tenants.api_keys (
    key_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants.tenants(tenant_id),
    user_id UUID REFERENCES tenants.users(user_id),
    key_hash TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    scopes TEXT[] DEFAULT ARRAY['messages:send', 'messages:read'],

    -- Rate limiting
    rate_limit_per_minute INT DEFAULT 1000,

    -- Status
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    expires_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    usage_count BIGINT DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY HASH (tenant_id);

CREATE INDEX idx_api_keys_tenant ON tenants.api_keys(tenant_id);
CREATE INDEX idx_api_keys_hash ON tenants.api_keys(key_hash);

-- =======================
-- TENANT USAGE TRACKING
-- =======================

CREATE TABLE IF NOT EXISTS tenants.usage_stats (
    stat_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants.tenants(tenant_id),
    metric_name TEXT NOT NULL,
    bucket TIMESTAMPTZ NOT NULL,
    value BIGINT NOT NULL DEFAULT 0,
    metadata JSONB DEFAULT '{}'::jsonb,

    UNIQUE(tenant_id, metric_name, bucket)
) PARTITION BY RANGE (bucket);

-- Create partitions for usage stats (monthly)
CREATE TABLE tenants.usage_stats_2025_01 PARTITION OF tenants.usage_stats
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE tenants.usage_stats_2025_02 PARTITION OF tenants.usage_stats
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
CREATE TABLE tenants.usage_stats_2025_03 PARTITION OF tenants.usage_stats
    FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');

CREATE INDEX idx_usage_stats_tenant_metric ON tenants.usage_stats(tenant_id, metric_name, bucket DESC);

-- =======================
-- CONFIGURATION MANAGEMENT
-- =======================

CREATE TABLE IF NOT EXISTS config.channel_configs (
    config_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants.tenants(tenant_id),
    channel TEXT NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'messenger', 'viber', 'rcs', 'sms', 'ussd')),

    -- Channel-specific settings
    settings JSONB NOT NULL DEFAULT '{}'::jsonb,
    credentials JSONB NOT NULL DEFAULT '{}'::jsonb, -- Encrypted

    -- Status
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'testing')),
    enabled BOOLEAN DEFAULT true,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(tenant_id, channel)
) PARTITION BY HASH (tenant_id);

CREATE INDEX idx_channel_configs_tenant ON config.channel_configs(tenant_id);

-- =======================
-- MESSAGE ROUTING (Metadata only, bulk data in ScyllaDB)
-- =======================

CREATE TABLE IF NOT EXISTS messaging.routes (
    route_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants.tenants(tenant_id),
    name TEXT NOT NULL,
    channel TEXT NOT NULL,

    -- Routing rules
    priority INT DEFAULT 50,
    conditions JSONB DEFAULT '{}'::jsonb,

    -- Provider settings
    provider TEXT NOT NULL,
    provider_config JSONB DEFAULT '{}'::jsonb,

    -- Performance
    success_rate NUMERIC(5,4) DEFAULT 0.9999,
    avg_latency_ms INT DEFAULT 100,
    cost_per_message NUMERIC(10,6) DEFAULT 0.001,

    -- Status
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'testing')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY HASH (tenant_id);

CREATE INDEX idx_routes_tenant ON messaging.routes(tenant_id);
CREATE INDEX idx_routes_channel ON messaging.routes(tenant_id, channel);

-- =======================
-- COMPLIANCE & AUDIT
-- =======================

CREATE TABLE IF NOT EXISTS compliance.audit_log (
    audit_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID REFERENCES tenants.tenants(tenant_id),
    user_id UUID REFERENCES tenants.users(user_id),

    -- Event details
    event_type TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,
    action TEXT NOT NULL,

    -- Context
    ip_address INET,
    user_agent TEXT,
    region TEXT,

    -- Data
    old_data JSONB,
    new_data JSONB,
    metadata JSONB DEFAULT '{}'::jsonb,

    -- Blockchain reference (for immutable audit trail)
    blockchain_tx_hash TEXT,
    blockchain_block_number BIGINT,

    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (timestamp);

-- Create monthly partitions
CREATE TABLE compliance.audit_log_2025_01 PARTITION OF compliance.audit_log
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE compliance.audit_log_2025_02 PARTITION OF compliance.audit_log
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');

CREATE INDEX idx_audit_tenant_timestamp ON compliance.audit_log(tenant_id, timestamp DESC);
CREATE INDEX idx_audit_user ON compliance.audit_log(user_id, timestamp DESC);
CREATE INDEX idx_audit_event_type ON compliance.audit_log(event_type, timestamp DESC);

-- =======================
-- ROW LEVEL SECURITY (RLS)
-- =======================

-- Enable RLS on tenant-scoped tables
ALTER TABLE tenants.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenants.api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE config.channel_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE messaging.routes ENABLE ROW LEVEL SECURITY;

-- Create policies for tenant isolation
CREATE POLICY tenant_isolation_users ON tenants.users
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation_api_keys ON tenants.api_keys
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation_configs ON config.channel_configs
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation_routes ON messaging.routes
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- =======================
-- FUNCTIONS & TRIGGERS
-- =======================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to all tables with updated_at
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants.tenants
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON tenants.users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_configs_updated_at BEFORE UPDATE ON config.channel_configs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_routes_updated_at BEFORE UPDATE ON messaging.routes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Function to create audit log entry
CREATE OR REPLACE FUNCTION create_audit_log()
RETURNS TRIGGER AS $$
BEGIN
    IF (TG_OP = 'DELETE') THEN
        INSERT INTO compliance.audit_log (
            tenant_id, event_type, resource_type, resource_id,
            action, old_data, timestamp
        ) VALUES (
            OLD.tenant_id,
            TG_TABLE_NAME,
            TG_TABLE_SCHEMA || '.' || TG_TABLE_NAME,
            OLD.tenant_id::text,
            'DELETE',
            row_to_json(OLD),
            NOW()
        );
        RETURN OLD;
    ELSIF (TG_OP = 'UPDATE') THEN
        INSERT INTO compliance.audit_log (
            tenant_id, event_type, resource_type, resource_id,
            action, old_data, new_data, timestamp
        ) VALUES (
            NEW.tenant_id,
            TG_TABLE_NAME,
            TG_TABLE_SCHEMA || '.' || TG_TABLE_NAME,
            NEW.tenant_id::text,
            'UPDATE',
            row_to_json(OLD),
            row_to_json(NEW),
            NOW()
        );
        RETURN NEW;
    ELSIF (TG_OP = 'INSERT') THEN
        INSERT INTO compliance.audit_log (
            tenant_id, event_type, resource_type, resource_id,
            action, new_data, timestamp
        ) VALUES (
            NEW.tenant_id,
            TG_TABLE_NAME,
            TG_TABLE_SCHEMA || '.' || TG_TABLE_NAME,
            NEW.tenant_id::text,
            'INSERT',
            row_to_json(NEW),
            NOW()
        );
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Apply audit logging to critical tables
CREATE TRIGGER audit_tenants AFTER INSERT OR UPDATE OR DELETE ON tenants.tenants
    FOR EACH ROW EXECUTE FUNCTION create_audit_log();

CREATE TRIGGER audit_users AFTER INSERT OR UPDATE OR DELETE ON tenants.users
    FOR EACH ROW EXECUTE FUNCTION create_audit_log();

-- =======================
-- SEED DATA
-- =======================

-- Insert default tenant for testing
INSERT INTO tenants.tenants (
    name, slug, tier, region, max_messages_per_day, max_storage_gb
) VALUES (
    'Acme Corporation', 'acme', 'enterprise', 'us-east', 1000000, 1000
) ON CONFLICT (slug) DO NOTHING;

-- Grant permissions
GRANT USAGE ON SCHEMA tenants TO catalyst;
GRANT USAGE ON SCHEMA messaging TO catalyst;
GRANT USAGE ON SCHEMA analytics TO catalyst;
GRANT USAGE ON SCHEMA compliance TO catalyst;
GRANT USAGE ON SCHEMA config TO catalyst;

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA tenants TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA messaging TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA analytics TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA compliance TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA config TO catalyst;

GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA tenants TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA messaging TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA analytics TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA compliance TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA config TO catalyst;

ALTER DEFAULT PRIVILEGES IN SCHEMA tenants GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA messaging GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA analytics GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA compliance GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA config GRANT ALL ON TABLES TO catalyst;

-- Optimize for geo-distributed queries
ALTER TABLE tenants.tenants SET (autovacuum_vacuum_scale_factor = 0.05);
ALTER TABLE compliance.audit_log SET (autovacuum_vacuum_scale_factor = 0.1);

-- Enable query statistics
ALTER SYSTEM SET track_activities = on;
ALTER SYSTEM SET track_counts = on;
ALTER SYSTEM SET track_io_timing = on;
ALTER SYSTEM SET track_functions = 'all';
ALTER SYSTEM SET track_activity_query_size = 4096;
