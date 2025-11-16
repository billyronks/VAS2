-- Database initialization script for Project Catalyst
-- This script runs automatically when PostgreSQL container starts

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "btree_gin";
CREATE EXTENSION IF NOT EXISTS "btree_gist";

-- Create schemas for each service
CREATE SCHEMA IF NOT EXISTS sdp;
CREATE SCHEMA IF NOT EXISTS umh;
CREATE SCHEMA IF NOT EXISTS firewall;
CREATE SCHEMA IF NOT EXISTS interactive;
CREATE SCHEMA IF NOT EXISTS compliance;
CREATE SCHEMA IF NOT EXISTS messaging;
CREATE SCHEMA IF NOT EXISTS analytics;

-- Create audit log function
CREATE OR REPLACE FUNCTION audit_trigger_func()
RETURNS TRIGGER AS $$
BEGIN
    IF (TG_OP = 'DELETE') THEN
        INSERT INTO compliance.audit_log (
            table_name, operation, old_data, changed_by, changed_at
        ) VALUES (
            TG_TABLE_NAME, TG_OP, row_to_json(OLD), current_user, NOW()
        );
        RETURN OLD;
    ELSIF (TG_OP = 'UPDATE') THEN
        INSERT INTO compliance.audit_log (
            table_name, operation, old_data, new_data, changed_by, changed_at
        ) VALUES (
            TG_TABLE_NAME, TG_OP, row_to_json(OLD), row_to_json(NEW), current_user, NOW()
        );
        RETURN NEW;
    ELSIF (TG_OP = 'INSERT') THEN
        INSERT INTO compliance.audit_log (
            table_name, operation, new_data, changed_by, changed_at
        ) VALUES (
            TG_TABLE_NAME, TG_OP, row_to_json(NEW), current_user, NOW()
        );
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Compliance schema tables
CREATE TABLE IF NOT EXISTS compliance.audit_log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_name TEXT NOT NULL,
    operation TEXT NOT NULL,
    old_data JSONB,
    new_data JSONB,
    changed_by TEXT NOT NULL,
    changed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}'::jsonb
);

CREATE INDEX idx_audit_log_table ON compliance.audit_log(table_name);
CREATE INDEX idx_audit_log_timestamp ON compliance.audit_log(changed_at DESC);
CREATE INDEX idx_audit_log_metadata ON compliance.audit_log USING GIN(metadata);

-- Grant permissions
GRANT USAGE ON SCHEMA sdp TO catalyst;
GRANT USAGE ON SCHEMA umh TO catalyst;
GRANT USAGE ON SCHEMA firewall TO catalyst;
GRANT USAGE ON SCHEMA interactive TO catalyst;
GRANT USAGE ON SCHEMA compliance TO catalyst;
GRANT USAGE ON SCHEMA messaging TO catalyst;
GRANT USAGE ON SCHEMA analytics TO catalyst;

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA sdp TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA umh TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA firewall TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA interactive TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA compliance TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA messaging TO catalyst;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA analytics TO catalyst;

GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA sdp TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA umh TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA firewall TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA interactive TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA compliance TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA messaging TO catalyst;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA analytics TO catalyst;

-- Set default privileges
ALTER DEFAULT PRIVILEGES IN SCHEMA sdp GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA umh GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA firewall GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA interactive GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA compliance GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA messaging GRANT ALL ON TABLES TO catalyst;
ALTER DEFAULT PRIVILEGES IN SCHEMA analytics GRANT ALL ON TABLES TO catalyst;
