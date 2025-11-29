# Multi-Tenant Geo-Distributed Deployment Guide

## 🎯 Overview

This guide covers the deployment and operation of the Project Catalyst platform with the new **multi-tenant, geo-distributed database architecture** using:

- **YugabyteDB**: Core transactional data with strong consistency
- **ScyllaDB**: High-throughput messaging and time-series data
- **Dragonflydb**: Ultra-fast caching (25x faster than Redis)
- **MongoDB**: Flexible schema data (chatbots, analytics)

## 🏗️ Architecture Highlights

### Database Selection Rationale

| Database | Purpose | Key Features | Performance |
|----------|---------|--------------|-------------|
| **YugabyteDB** | Tenants, users, configs, billing | PostgreSQL-compatible, ACID, geo-distributed | 100K+ TPS, 2-5ms latency |
| **ScyllaDB** | Messages, events, metrics | Ultra-high throughput, Cassandra-compatible | 1M+ ops/sec, <10ms P99 |
| **Dragonflydb** | Caching, sessions, rate limiting | Redis-compatible, multi-threaded | 4M+ ops/sec, <1ms latency |
| **MongoDB** | Chatbots, analytics aggregations | Document model, flexible schemas | 100K+ ops/sec, 5-10ms |

### Multi-Region Deployment

```
┌─────────────────────────────────────────────────────────────┐
│                   Global Load Balancer                       │
│                  (GeoDNS + Anycast)                         │
└─────────────┬─────────────────────────┬─────────────────────┘
              │                         │
    ┌─────────▼────────┐      ┌────────▼─────────┐
    │   US-EAST        │      │   EU-WEST        │
    │   (Primary)      │      │   (Secondary)    │
    └─────────┬────────┘      └────────┬─────────┘
              │                         │
    ┌─────────▼─────────────────────────▼─────────┐
    │          Database Layer                      │
    │                                              │
    │  YugabyteDB: Multi-region (Raft consensus)  │
    │  ScyllaDB: Multi-DC (eventual consistency)  │
    │  Dragonflydb: Per-region cache              │
    │  MongoDB: Sharded cluster (replica sets)    │
    └──────────────────────────────────────────────┘
```

## 📦 Prerequisites

### Infrastructure Requirements

**Production Environment:**
- Kubernetes cluster 1.27+
- Minimum 5 worker nodes (3+ recommended per region)
- Each node: 16 CPU cores, 64GB RAM, 1TB NVMe SSD
- Network: 10 Gbps between nodes
- Multi-region connectivity: <50ms latency preferred

**Development Environment:**
- Docker Desktop with 16GB RAM, 8 CPU cores
- 100GB available disk space
- Docker Compose v2.20+

### Software Requirements

- kubectl 1.27+
- Helm 3.13+
- Docker 24.0+
- YugabyteDB CLI (ysqlsh)
- cqlsh (ScyllaDB)
- mongosh (MongoDB)

## 🚀 Quick Start (Development)

### 1. Start Multi-Tenant Stack

```bash
# Clone repository
git clone https://github.com/your-org/VAS.git
cd VAS/project-catalyst

# Start all databases
docker-compose -f docker-compose.multi-tenant.yml up -d

# Wait for all services to be healthy (2-3 minutes)
docker-compose -f docker-compose.multi-tenant.yml ps
```

### 2. Initialize Databases

**YugabyteDB (SQL):**
```bash
# Connect to YugabyteDB
docker exec -it catalyst-yugabytedb bin/ysqlsh -h localhost -U catalyst

# Run initialization script
\i /root/init-multi-tenant-db.sql
```

Or from host:
```bash
docker cp scripts/init-multi-tenant-db.sql catalyst-yugabytedb:/root/
docker exec -it catalyst-yugabytedb bin/ysqlsh -h localhost -U catalyst -f /root/init-multi-tenant-db.sql
```

**ScyllaDB (CQL):**
```bash
# Copy initialization script
docker cp scripts/init-scylladb.cql catalyst-scylladb:/tmp/

# Execute CQL script
docker exec -it catalyst-scylladb cqlsh -f /tmp/init-scylladb.cql
```

**MongoDB:**
```bash
# Wait for replica set to initialize (automatic)
sleep 30

# Create indexes
docker exec -it catalyst-mongodb mongosh --eval "
  use catalyst;
  db.chatbots.createIndex({ tenant_id: 1, bot_id: 1 }, { unique: true });
  db.analytics.createIndex({ tenant_id: 1, metric_name: 1, timestamp: -1 });
"
```

### 3. Verify Installation

```bash
# Check YugabyteDB
docker exec -it catalyst-yugabytedb bin/ysqlsh -h localhost -U catalyst -c "SELECT COUNT(*) FROM tenants.tenants;"

# Check ScyllaDB
docker exec -it catalyst-scylladb cqlsh -e "DESCRIBE KEYSPACE catalyst;"

# Check Dragonflydb
docker exec -it catalyst-dragonflydb redis-cli -a catalyst_dragonfly_pass PING

# Check MongoDB
docker exec -it catalyst-mongodb mongosh --eval "db.adminCommand('ping')"
```

### 4. Access Management UIs

- **YugabyteDB UI**: http://localhost:9000
- **ScyllaDB Monitoring**: http://localhost:3001
- **MongoDB Express**: http://localhost:8086
- **RedisInsight (Dragonflydb)**: http://localhost:8087
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Jaeger**: http://localhost:16686

## 🔧 Configuration

### Environment Variables

Create `.env` file:

```bash
# YugabyteDB
YUGABYTE_HOSTS=yugabytedb:5433
YUGABYTE_USER=catalyst
YUGABYTE_PASSWORD=catalyst_yugabyte_pass
YUGABYTE_DATABASE=catalyst

# ScyllaDB
SCYLLA_HOSTS=scylladb:9043
SCYLLA_KEYSPACE=catalyst
SCYLLA_CONSISTENCY=LOCAL_QUORUM
SCYLLA_LOCAL_DC=dc1

# Dragonflydb
DRAGONFLY_URL=redis://:catalyst_dragonfly_pass@dragonflydb:6379
DRAGONFLY_POOL_SIZE=100
DRAGONFLY_DEFAULT_TTL=15m

# MongoDB
MONGO_URI=mongodb://catalyst:catalyst_mongo_pass@mongodb:27017/catalyst?replicaSet=rs0
MONGO_DATABASE=catalyst
MONGO_MAX_POOL_SIZE=100

# Application
SERVICE_ENV=development
LOG_LEVEL=debug
```

### Database-Specific Configuration

**YugabyteDB Connection:**
```go
config := yugabyte.Config{
    Hosts:              []string{"yugabytedb:5433"},
    Port:               5433,
    Username:           "catalyst",
    Password:           os.Getenv("YUGABYTE_PASSWORD"),
    Database:           "catalyst",
    SSLMode:            "disable",  // "require" in production
    MinConns:           10,
    MaxConns:           100,
    MaxConnLifetime:    1 * time.Hour,
    MaxConnIdleTime:    15 * time.Minute,
    PreferredRegion:    "us-east",
    TopologyAware:      true,
    DefaultIsolation:   "REPEATABLE READ",
}

client, err := yugabyte.NewClient(context.Background(), config)
```

**ScyllaDB Connection:**
```go
config := scylla.Config{
    Hosts:              []string{"scylladb:9043"},
    Port:               9043,
    Keyspace:           "catalyst",
    Consistency:        gocql.LocalQuorum,
    LocalDC:            "dc1",
    NumConns:           4,
    PageSize:           5000,
    DataCenters:        []string{"us-east", "eu-west"},
    ReplicationFactor:  3,
}

client, err := scylla.NewClient(config)
```

**Dragonflydb Connection:**
```go
config := dragonfly.Config{
    Addrs:              []string{"dragonflydb:6379"},
    Password:           os.Getenv("DRAGONFLY_PASSWORD"),
    PoolSize:           100,
    MinIdleConns:       10,
    DefaultTTL:         15 * time.Minute,
    MaxPipeline:        1000,
}

client, err := dragonfly.NewClient(config)
```

**MongoDB Connection:**
```go
config := mongodb.Config{
    URI:                os.Getenv("MONGO_URI"),
    Database:           "catalyst",
    MinPoolSize:        10,
    MaxPoolSize:        100,
    ConnectTimeout:     10 * time.Second,
    ReadPreference:     "primaryPreferred",
    WriteConcern:       "majority",
}

client, err := mongodb.NewClient(context.Background(), config)
```

## 🏢 Multi-Tenancy

### Tenant Isolation Levels

**Level 1: Shared Database, Shared Schema** (Free tier)
```go
// Row-level tenant_id filtering
pool, _ := ybClient.GetPool(ctx, tenantID, yugabyte.TierFree)

// RLS automatically filters by tenant
rows, _ := ybClient.Query(ctx, tenantID, yugabyte.TierFree,
    "SELECT * FROM users WHERE email = $1", email)
```

**Level 2: Shared Database, Dedicated Schema** (Pro tier)
```go
// Enterprise tenants get dedicated schema
schemaName := fmt.Sprintf("tenant_%s", tenantID)
tx.Exec(ctx, fmt.Sprintf("SET search_path TO %s", schemaName))
```

**Level 3: Dedicated Database Instance** (Enterprise tier)
```go
// Enterprise+ gets dedicated connection pool
pool, _ := ybClient.GetPool(ctx, tenantID, yugabyte.TierEnterprise)
```

### Creating a Tenant

```go
import "github.com/project-catalyst/pkg/database/yugabyte"

// Create tenant
tenantID := uuid.New().String()
err := ybClient.CreateTenant(ctx, tenantID, yugabyte.TierPro, "us-east")

// Create tenant-specific resources in other databases
// ScyllaDB - insert tenant record
// MongoDB - create collections with sharding
// Dragonflydb - initialize cache namespace
```

### Tenant Data Isolation

**YugabyteDB (Row-Level Security):**
```sql
-- Automatic per-request tenant filtering
SET app.current_tenant = '550e8400-e29b-41d4-a716-446655440000';

-- All queries automatically filtered
SELECT * FROM users;  -- Only returns current tenant's users
```

**ScyllaDB (Partition Key):**
```cql
-- Tenant is partition key for isolation
SELECT * FROM messages
WHERE tenant_id = 550e8400-e29b-41d4-a716-446655440000;
```

**Dragonflydb (Key Prefixing):**
```go
// Automatic tenant prefix
cache.Set(ctx, tenantID, "user:123", userData, 15*time.Minute)
// Stored as: "catalyst:tenant:550e8400:user:123"
```

**MongoDB (Shard Key):**
```javascript
// Sharded by tenant_id for isolation
db.chatbots.find({ tenant_id: "550e8400-e29b-41d4-a716-446655440000" })
```

## 🌍 Geo-Distribution

### Multi-Region Setup (Production)

**Region Configuration:**
```yaml
regions:
  - name: us-east
    primary: true
    databases:
      yugabyte: us-east-1a, us-east-1b, us-east-1c
      scylla: us-east-1a, us-east-1b, us-east-1c
      dragonfly: us-east-1a, us-east-1b
      mongo: us-east-1a, us-east-1b, us-east-1c

  - name: eu-west
    primary: false
    databases:
      yugabyte: eu-west-1a, eu-west-1b, eu-west-1c
      scylla: eu-west-1a, eu-west-1b, eu-west-1c
      dragonfly: eu-west-1a, eu-west-1b
      mongo: eu-west-1a, eu-west-1b, eu-west-1c
```

**YugabyteDB Multi-Region:**
```sql
-- Create tablespace for each region
CREATE TABLESPACE us_east_ts WITH (replica_placement='{
  "num_replicas": 3,
  "placement_blocks": [
    {"cloud": "aws", "region": "us-east-1", "zone": "us-east-1a", "min_num_replicas": 1},
    {"cloud": "aws", "region": "us-east-1", "zone": "us-east-1b", "min_num_replicas": 1},
    {"cloud": "aws", "region": "us-east-1", "zone": "us-east-1c", "min_num_replicas": 1}
  ]
}');

-- Assign tables to tablespaces
ALTER TABLE tenants.tenants SET TABLESPACE us_east_ts;
```

**ScyllaDB Multi-DC:**
```cql
-- Multi-DC replication
CREATE KEYSPACE catalyst
  WITH replication = {
    'class': 'NetworkTopologyStrategy',
    'us-east': 3,
    'eu-west': 3,
    'ap-south': 3
  };
```

### Data Residency

**GDPR Compliance:**
```go
// Enforce data residency for EU tenants
if tenant.Region == "eu-west" {
    config.PreferredRegion = "eu-west"
    config.DataResidencyRegions = []string{"eu-west"}
}
```

**Regional Routing:**
```go
func RouteToNearestRegion(userIP string) string {
    region := geoip.GetRegion(userIP)

    regionMap := map[string]string{
        "US": "us-east",
        "CA": "us-east",
        "GB": "eu-west",
        "DE": "eu-west",
        "SG": "ap-south",
        "AU": "ap-south",
    }

    return regionMap[region]
}
```

## 📊 Monitoring

### Database Metrics

**Prometheus Queries:**

```promql
# YugabyteDB TPS
rate(yugabytedb_transactions_total[1m])

# ScyllaDB Write Latency P99
scylla_storage_proxy_coordinator_write_latency_p99

# Dragonflydb Hit Rate
dragonflydb_keyspace_hits / (dragonflydb_keyspace_hits + dragonflydb_keyspace_misses)

# MongoDB Operations
rate(mongodb_ss_opcounters_command[1m])
```

**Grafana Dashboards:**
- Database Overview
- Per-Tenant Metrics
- Multi-Region Performance
- Cost Analysis

### Health Checks

```bash
# All databases
make db-health-check

# Individual checks
curl http://localhost:8080/health/yugabyte
curl http://localhost:8080/health/scylla
curl http://localhost:8080/health/dragonfly
curl http://localhost:8080/health/mongodb
```

## 🔐 Security

### Encryption

**At Rest:**
- YugabyteDB: AES-256 encryption
- ScyllaDB: Transparent data encryption
- Dragonflydb: Memory encryption
- MongoDB: Encrypted storage engine

**In Transit:**
- TLS 1.3 for all database connections
- mTLS between services
- Certificate rotation every 90 days

### Access Control

**YugabyteDB:**
```sql
-- Role-based access
CREATE ROLE tenant_user WITH LOGIN PASSWORD 'secure_pass';
GRANT USAGE ON SCHEMA tenants TO tenant_user;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA tenants TO tenant_user;

-- Enable RLS
ALTER TABLE tenants.users ENABLE ROW LEVEL SECURITY;
```

**ScyllaDB:**
```cql
-- Create roles
CREATE ROLE tenant_role WITH PASSWORD = 'secure_pass' AND LOGIN = true;
GRANT SELECT, MODIFY ON KEYSPACE catalyst TO tenant_role;
```

## 🚀 Performance Optimization

### Tuning Guidelines

**YugabyteDB:**
```sql
-- Optimize for read-heavy workloads
ALTER TABLE tenants SET (autovacuum_vacuum_scale_factor = 0.05);

-- Enable parallel queries
SET yb_enable_optimizer_statistics = on;
SET yb_enable_base_scans_cost_model = on;
```

**ScyllaDB:**
```cql
-- Optimize compaction
ALTER TABLE messages
  WITH compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_size': 1,
    'compaction_window_unit': 'DAYS'
  };

-- Enable caching
ALTER TABLE messages
  WITH caching = {
    'keys': 'ALL',
    'rows_per_partition': '100'
  };
```

**Dragonflydb:**
```go
// Pipeline for batch operations
pipe := cache.Pipeline(tenantID)
for _, item := range items {
    pipe.Set(item.Key, item.Value, 15*time.Minute)
}
pipe.Exec(ctx)
```

**MongoDB:**
```javascript
// Optimize indexes
db.chatbots.createIndex(
  { tenant_id: 1, updated_at: -1 },
  { name: "tenant_updated_idx", background: true }
);

// Enable sharding
sh.shardCollection("catalyst.chatbots", { tenant_id: "hashed" });
```

## 📈 Scaling

### Horizontal Scaling

**Add YugabyteDB Node:**
```bash
# Add tablet server
yugabyted start --join=master1:7100 --base_dir=/data/yb-data
```

**Add ScyllaDB Node:**
```bash
# Add node to cluster
docker run -d \
  --name scylla-node2 \
  --network catalyst-network \
  scylladb/scylla:5.4 \
  --seeds=scylladb \
  --smp 4
```

**Scale Dragonflydb:**
```yaml
# Kubernetes HPA
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: dragonfly-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: dragonfly
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 70
```

**Scale MongoDB Shards:**
```javascript
// Add shard
sh.addShard("rs1/mongo4:27017,mongo5:27017,mongo6:27017");

// Split chunks
sh.splitAt("catalyst.analytics", { tenant_id: "median_value" });
```

## 🛠️ Troubleshooting

### Common Issues

**YugabyteDB Connection Issues:**
```bash
# Check tablet servers
yb-admin list_all_tablet_servers

# Check replication lag
SELECT * FROM yb_replication_lag();
```

**ScyllaDB Performance:**
```bash
# Check compaction
nodetool compactionstats

# Check repairs
nodetool repair -pr catalyst
```

**Dragonflydb Memory:**
```bash
# Check memory usage
redis-cli -a password INFO MEMORY

# Evict keys
redis-cli -a password MEMORY PURGE
```

**MongoDB Slow Queries:**
```javascript
// Enable profiling
db.setProfilingLevel(1, { slowms: 100 });

// Check slow queries
db.system.profile.find().sort({ ts: -1 }).limit(10);
```

## 📚 Next Steps

1. **Read**: [Multi-Tenant Architecture](docs/architecture/MULTI_TENANT_GEO_DISTRIBUTED.md)
2. **Review**: Database client implementations in `pkg/database/`
3. **Explore**: Example implementations in `examples/multi-tenant/`
4. **Deploy**: Production deployment with Helm charts
5. **Monitor**: Set up Grafana dashboards

## 🤝 Support

- **Documentation**: https://docs.catalyst.example.com
- **Issues**: https://github.com/your-org/VAS/issues
- **Community**: https://community.catalyst.example.com

---

**Last Updated**: 2025-11-16
**Version**: 2.0.0
**Platform**: Multi-Tenant Geo-Distributed Architecture
