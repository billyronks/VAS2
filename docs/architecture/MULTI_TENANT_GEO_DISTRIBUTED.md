# Multi-Tenant Geo-Distributed Architecture

## Database Selection Strategy

### Database Assignments by Use Case

| Database | Use Case | Rationale |
|----------|----------|-----------|
| **YugabyteDB** | Core transactional data (tenants, users, configs, billing) | PostgreSQL-compatible, ACID, geo-distributed, multi-region consistency |
| **ScyllaDB** | Messages, events, delivery receipts, time-series metrics | Ultra-high throughput (1M+ ops/sec), low latency, excellent for geo-replication |
| **Dragonflydb** | Caching, session storage, rate limiting, temporary data | 25x faster than Redis, multi-threaded, drop-in Redis replacement |
| **MongoDB** | Chatbot configs, analytics aggregations, flexible schemas | Document model for semi-structured data, geo-sharding |

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Global Load Balancer                          │
│                    (GeoDNS + Anycast Routing)                       │
└────────────┬────────────────────────────────┬──────────────────────┘
             │                                 │
   ┌─────────▼─────────┐            ┌─────────▼─────────┐
   │   Region: US-EAST │            │   Region: EU-WEST │
   │   (Primary)       │            │   (Secondary)     │
   └─────────┬─────────┘            └─────────┬─────────┘
             │                                 │
   ┌─────────▼─────────────────────────────────▼─────────┐
   │              API Gateway Layer (Regional)            │
   │         (Tenant Resolution + Request Routing)        │
   └─────────┬─────────────────────────────────┬─────────┘
             │                                 │
   ┌─────────▼──────────┐          ┌──────────▼─────────┐
   │  Microservices     │          │  Microservices     │
   │  - SDP Core        │◄────────►│  - SDP Core        │
   │  - UMH Core        │  Sync    │  - UMH Core        │
   │  - Messaging Hub   │          │  - Messaging Hub   │
   └─────────┬──────────┘          └──────────┬─────────┘
             │                                 │
   ┌─────────▼─────────────────────────────────▼─────────┐
   │                  Database Layer                      │
   │                                                       │
   │  YugabyteDB (Multi-Region, Active-Active)           │
   │  ├─ US-EAST: Primary                                │
   │  ├─ EU-WEST: Replica                                │
   │  └─ AP-SOUTH: Replica                               │
   │                                                       │
   │  ScyllaDB (Multi-DC, Eventual Consistency)          │
   │  ├─ US-EAST: RF=3                                   │
   │  ├─ EU-WEST: RF=3                                   │
   │  └─ AP-SOUTH: RF=3                                  │
   │                                                       │
   │  Dragonflydb (Per-Region Cache)                     │
   │  ├─ US-EAST: Master + Replica                       │
   │  └─ EU-WEST: Master + Replica                       │
   │                                                       │
   │  MongoDB (Sharded Cluster)                          │
   │  ├─ US-EAST: Shard 1, 2                            │
   │  └─ EU-WEST: Shard 3, 4                            │
   └──────────────────────────────────────────────────────┘
```

## Multi-Tenancy Strategy

### 1. Tenant Isolation Models

**Level 1: Shared Database, Shared Schema** (Small tenants)
- Single database instance
- Row-level tenant_id filtering
- Cost-effective for many small tenants

**Level 2: Shared Database, Separate Schema** (Medium tenants)
- Dedicated schema per tenant
- Better isolation and performance
- Independent schema evolution

**Level 3: Dedicated Database** (Enterprise tenants)
- Fully isolated database instance
- Maximum security and performance
- Dedicated resources and SLAs

### 2. Tenant ID Propagation

```go
type TenantContext struct {
    TenantID    string
    TenantTier  string  // free, pro, enterprise
    Region      string  // us-east, eu-west, ap-south
    DataCenter  string  // primary, secondary
}

// Every request carries tenant context
ctx = context.WithValue(ctx, "tenant", tenantContext)
```

### 3. Data Partitioning Strategy

#### YugabyteDB (YSQL)
```sql
-- Tenant-aware partitioning
CREATE TABLE tenants (
    tenant_id UUID PRIMARY KEY,
    name TEXT,
    tier TEXT,
    region TEXT,
    created_at TIMESTAMPTZ
) SPLIT INTO 16 TABLETS;

-- Partition by tenant_id for optimal distribution
CREATE TABLE messages (
    message_id UUID,
    tenant_id UUID,
    content JSONB,
    created_at TIMESTAMPTZ,
    PRIMARY KEY (tenant_id, message_id)
) PARTITION BY HASH (tenant_id);
```

#### ScyllaDB (CQL)
```cql
-- Messages table with tenant-based partitioning
CREATE TABLE messages (
    tenant_id uuid,
    message_id timeuuid,
    channel text,
    sender text,
    recipient text,
    content text,
    metadata map<text, text>,
    created_at timestamp,
    PRIMARY KEY ((tenant_id), message_id)
) WITH CLUSTERING ORDER BY (message_id DESC)
  AND default_time_to_live = 2592000; -- 30 days retention

-- Time-series metrics
CREATE TABLE metrics (
    tenant_id uuid,
    metric_name text,
    bucket timestamp,
    value counter,
    PRIMARY KEY ((tenant_id, metric_name), bucket)
) WITH CLUSTERING ORDER BY (bucket DESC);
```

#### MongoDB
```javascript
// Shard by tenant_id
sh.shardCollection("catalyst.chatbots", { tenant_id: "hashed" })
sh.shardCollection("catalyst.analytics", { tenant_id: "hashed", date: 1 })
```

## Geo-Distribution Strategy

### 1. Multi-Region Deployment

**Regions:**
- **US-EAST** (Primary): N. Virginia
- **EU-WEST** (Secondary): Ireland
- **AP-SOUTH** (Secondary): Singapore

**Data Residency:**
- Tenant data stored in preferred region
- Cross-region replication for DR
- GDPR-compliant data localization

### 2. Consistency Models

| Database | Consistency | Replication | Failover |
|----------|-------------|-------------|----------|
| YugabyteDB | Strong consistency (Raft) | Synchronous | Automatic (3-5s) |
| ScyllaDB | Tunable (eventual/strong) | Asynchronous | Manual/Automatic |
| Dragonflydb | Per-region cache | Active-Active | Automatic |
| MongoDB | Configurable | Replica set | Automatic |

### 3. Conflict Resolution

**YugabyteDB**: MVCC with timestamp-based conflict resolution
**ScyllaDB**: Last-write-wins (LWW) with timestamps
**MongoDB**: Oplogs with conflict detection

### 4. Cross-Region Routing

```go
func (r *Router) RouteRequest(ctx context.Context, tenant *Tenant) string {
    // Route to tenant's preferred region
    if tenant.PreferredRegion != "" {
        return tenant.PreferredRegion
    }

    // Route based on user location
    userRegion := geoip.GetRegion(ctx)
    return r.NearestRegion(userRegion)
}
```

## Performance Characteristics

### YugabyteDB
- **Throughput**: 100K+ TPS per region
- **Latency**: 2-5ms (local), 50-100ms (cross-region)
- **Consistency**: Linearizable reads/writes
- **Availability**: 99.99% (3 AZ), 99.999% (multi-region)

### ScyllaDB
- **Throughput**: 1M+ ops/sec per node
- **Latency**: Sub-millisecond (P99 < 10ms)
- **Scalability**: Linear scaling to 1000+ nodes
- **Availability**: 99.999% (RF=3, multi-DC)

### Dragonflydb
- **Throughput**: 4M+ ops/sec (single node)
- **Latency**: < 1ms (P99)
- **Memory**: Efficient memory usage vs Redis
- **Multi-threading**: Better CPU utilization

### MongoDB
- **Throughput**: 100K+ ops/sec (sharded)
- **Latency**: 5-10ms (local)
- **Flexibility**: Schema-less, easy evolution
- **Availability**: 99.99% (replica set)

## Data Flow Examples

### 1. Message Send (Cross-Region)

```
User (EU) → API Gateway (EU-WEST)
    ↓
Messaging Hub (EU-WEST)
    ↓
[Dragonflydb Cache Check] → Cache Miss
    ↓
[YugabyteDB] Read tenant config (local replica)
    ↓
[ScyllaDB] Write message (local DC, replicate async)
    ↓
[Dragonflydb] Cache tenant config
    ↓
Channel Delivery (WhatsApp/Telegram)
    ↓
[ScyllaDB] Update delivery status
```

### 2. Tenant Creation (Multi-Region)

```
Admin API → API Gateway (US-EAST)
    ↓
[YugabyteDB] Write tenant (Primary)
    ↓ (Synchronous replication via Raft)
[YugabyteDB] Replicate to EU-WEST (50ms)
    ↓
[YugabyteDB] Replicate to AP-SOUTH (100ms)
    ↓
[MongoDB] Create tenant collections (sharded)
    ↓
[Dragonflydb] Invalidate cache globally
```

### 3. Analytics Query (Aggregation)

```
Dashboard Request → API Gateway
    ↓
[Dragonflydb] Check aggregated cache
    ↓ (Cache miss)
[MongoDB] Query analytics collection
    ↓ (Aggregation pipeline)
Compute aggregations across shards
    ↓
[Dragonflydb] Cache result (TTL: 5 min)
    ↓
Return to client
```

## Tenant Data Isolation

### Database-Level Isolation

```go
// YugabyteDB tenant connection pool
type TenantDB struct {
    pools map[string]*pgxpool.Pool // tenant_id -> connection pool
}

func (t *TenantDB) GetPool(tenantID string) (*pgxpool.Pool, error) {
    pool, exists := t.pools[tenantID]
    if !exists {
        // Create dedicated pool for enterprise tenant
        config := generatePoolConfig(tenantID)
        pool, err := pgxpool.ConnectConfig(context.Background(), config)
        if err != nil {
            return nil, err
        }
        t.pools[tenantID] = pool
    }
    return pool, nil
}
```

### Row-Level Security

```sql
-- YugabyteDB RLS policies
ALTER TABLE messages ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON messages
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Set tenant context per connection
SET app.current_tenant = '550e8400-e29b-41d4-a716-446655440000';
```

### ScyllaDB Keyspace Isolation

```cql
-- Enterprise tenants get dedicated keyspaces
CREATE KEYSPACE tenant_550e8400_e29b_41d4_a716_446655440000
    WITH replication = {
        'class': 'NetworkTopologyStrategy',
        'us-east': 3,
        'eu-west': 3
    };
```

## Disaster Recovery

### RPO/RTO Targets

| Tier | RPO | RTO | Strategy |
|------|-----|-----|----------|
| Free | 24h | 4h | Daily backups |
| Pro | 1h | 1h | Hourly backups + replication |
| Enterprise | 0 (zero data loss) | 5min | Synchronous replication + auto-failover |

### Backup Strategy

**YugabyteDB**:
- Distributed snapshots
- Point-in-time recovery (PITR)
- Cross-region backup replication

**ScyllaDB**:
- Incremental backups to S3
- Per-table backup/restore
- Cross-DC backup validation

**MongoDB**:
- Continuous backup (oplogs)
- Sharded backup coordination
- Selective restore by tenant

### Failover Procedures

**Automated Regional Failover**:
```yaml
# Health check triggers
- YugabyteDB leader election: < 5s
- ScyllaDB gossip protocol: automatic
- Dragonflydb failover: < 1s
- MongoDB replica promotion: 10-12s

# DNS updates
- GeoDNS TTL: 60s
- Health check interval: 5s
- Failover decision: 3 consecutive failures
```

## Cost Optimization

### Database Sizing by Tenant Tier

**Free Tier**:
- Shared YugabyteDB (t3.medium)
- Shared ScyllaDB node (i3.large)
- Shared Dragonflydb (r6g.large)
- Cost: $0.01 per tenant/month

**Pro Tier**:
- Dedicated schema in shared YugabyteDB
- Dedicated ScyllaDB table (shared cluster)
- Dedicated cache namespace
- Cost: $50 per tenant/month

**Enterprise Tier**:
- Dedicated YugabyteDB cluster (i3.2xlarge × 3)
- Dedicated ScyllaDB DC (i3.4xlarge × 3)
- Dedicated Dragonflydb (r6g.2xlarge × 2)
- Cost: $5,000+ per tenant/month

### Resource Quotas

```go
type TenantQuota struct {
    TenantID          string
    MaxMessagesPerDay int64
    MaxStorageGB      int64
    MaxAPICalls       int64
    MaxConcurrentConn int32

    // Database limits
    YugabyteMaxConnections int32
    ScyllaMaxThroughput    int64  // ops/sec
    DragonflyMaxMemory     int64  // bytes
    MongoMaxDocuments      int64
}
```

## Migration Strategy

### Phase 1: Parallel Run
- Deploy new databases alongside PostgreSQL/Redis
- Dual-write to both old and new systems
- Validate data consistency

### Phase 2: Gradual Migration
- Migrate tenants in waves (10% → 50% → 100%)
- Monitor performance and errors
- Rollback capability per tenant

### Phase 3: Cutover
- Switch reads to new databases
- Stop writes to old systems
- Decommission legacy infrastructure

## Monitoring & Observability

### Database Metrics

**YugabyteDB**:
```promql
# Replication lag
yugabytedb_replication_lag_seconds

# Transaction throughput
rate(yugabytedb_transactions_total[1m])

# Query latency P99
histogram_quantile(0.99, yugabytedb_query_duration_seconds)
```

**ScyllaDB**:
```promql
# Write latency
scylla_storage_proxy_coordinator_write_latency_p99

# Read throughput
rate(scylla_storage_proxy_coordinator_reads[1m])

# Compaction backlog
scylla_compaction_manager_pending_tasks
```

**Dragonflydb**:
```promql
# Hit rate
dragonflydb_keyspace_hits / (dragonflydb_keyspace_hits + dragonflydb_keyspace_misses)

# Memory usage
dragonflydb_used_memory_bytes

# Commands per second
rate(dragonflydb_commands_processed_total[1m])
```

**MongoDB**:
```promql
# Shard distribution
mongodb_mongos_sharding_chunks_per_shard

# Replication lag
mongodb_replset_member_replication_lag

# Query efficiency
mongodb_query_executor_scanned_objects / mongodb_query_executor_scanned
```

## Security

### Multi-Tenant Security

1. **Network Isolation**: VPC per region, private subnets
2. **Encryption at Rest**: All databases encrypted (AES-256)
3. **Encryption in Transit**: TLS 1.3 for all connections
4. **Access Control**:
   - YugabyteDB: RBAC with row-level security
   - ScyllaDB: Role-based authentication
   - MongoDB: RBAC with database-level permissions
5. **Audit Logging**: All tenant operations logged to compliance service
6. **Secrets Management**: HashiCorp Vault for credentials

### Compliance

- **GDPR**: Data residency enforcement, right to erasure
- **HIPAA**: Encryption, audit trails, access controls
- **SOC 2**: Continuous monitoring, incident response
- **PCI DSS**: Tokenization, encryption, access logging

---

## Summary

This architecture provides:

✅ **True Multi-Tenancy** with flexible isolation models
✅ **Global Geo-Distribution** across 3+ regions
✅ **Ultra-High Performance** (1M+ ops/sec)
✅ **99.999% Availability** with automatic failover
✅ **Linear Scalability** to millions of tenants
✅ **Cost Efficiency** with tiered resource allocation
✅ **Data Sovereignty** with regional data residency
✅ **Enterprise Security** with comprehensive isolation

**Database Optimization**:
- YugabyteDB: Perfect for ACID transactions + geo-distribution
- ScyllaDB: Ideal for high-throughput messaging workloads
- Dragonflydb: Superior caching performance
- MongoDB: Flexible for analytics and semi-structured data
