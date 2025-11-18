# Project Catalyst - Deployment Guide

**Version**: 2.0.0
**Last Updated**: 2025-11-16

## Table of Contents
1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Quick Start](#quick-start)
4. [Docker Compose Deployment](#docker-compose-deployment)
5. [Kubernetes Deployment](#kubernetes-deployment)
6. [CI/CD Pipelines](#cicd-pipelines)
7. [Geo-Distribution Setup](#geo-distribution-setup)
8. [Performance Tuning](#performance-tuning)
9. [Monitoring & Observability](#monitoring--observability)
10. [Troubleshooting](#troubleshooting)

---

## Overview

Project Catalyst is a high-performance, geo-distributed VAS platform designed for:
- **100,000+ TPS** throughput
- **Sub-50ms P99 latency**
- **Multi-region deployment** with automatic failover
- **Horizontal scalability** across multiple availability zones

### Architecture Highlights

- **Microservices**: 6 core services (SDP, UMH, Messaging Hub, Firewall, Interactive Gateway, Compliance)
- **Databases**: PostgreSQL 16 with streaming replication
- **Cache**: Redis 7 cluster (3+ nodes)
- **Messaging**: Kafka 3.6 (KRaft mode)
- **Observability**: Prometheus, Grafana, Jaeger

---

## Prerequisites

### Software Requirements
- **Docker**: 24.0+ with BuildKit enabled
- **Docker Compose**: 2.20+
- **Kubernetes**: 1.27+ (for production)
- **Helm**: 3.13+
- **kubectl**: 1.27+
- **Go**: 1.22+ (for local development)

### Hardware Requirements (Production)

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| CPU Cores | 16 | 64+ |
| RAM | 64 GB | 256 GB+ |
| Storage | 500 GB SSD | 2 TB NVMe SSD |
| Network | 1 Gbps | 10 Gbps+ |

### Cloud Resources

#### Per Region:
- **Compute**: 20-50 instances (auto-scaling)
- **Database**: Primary + 2 read replicas
- **Cache**: Redis cluster (3-5 nodes)
- **Load Balancer**: Application Load Balancer
- **CDN**: CloudFront or equivalent

---

## Quick Start

### 1. Clone Repository
```bash
git clone https://github.com/abiolaogu/VAS.git
cd VAS
```

### 2. Configure Environment
```bash
cp .env.example .env
# Edit .env with your configuration
nano .env
```

### 3. Start with Docker Compose
```bash
# Production deployment
docker-compose -f docker-compose.prod.yml up -d

# Check status
docker-compose -f docker-compose.prod.yml ps

# View logs
docker-compose -f docker-compose.prod.yml logs -f
```

### 4. Verify Deployment
```bash
# Check health endpoints
curl http://localhost:8080/healthz  # SDP Core
curl http://localhost:8081/healthz  # UMH Core
curl http://localhost:8085/healthz  # Messaging Hub

# Access Grafana
open http://localhost:3000  # Default: admin/admin

# Access Prometheus
open http://localhost:9090

# Access Jaeger
open http://localhost:16686
```

---

## Docker Compose Deployment

### Production Deployment

```bash
# Set environment variables
export POSTGRES_PASSWORD="your-secure-password"
export REPL_PASSWORD="replication-password"
export GRAFANA_PASSWORD="grafana-password"
export VERSION="2.0.0"
export COMMIT=$(git rev-parse --short HEAD)
export BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
export REGION="us-east-1"

# Build and start services
docker-compose -f docker-compose.prod.yml build
docker-compose -f docker-compose.prod.yml up -d

# Scale services
docker-compose -f docker-compose.prod.yml up -d --scale sdp-core=5
docker-compose -f docker-compose.prod.yml up -d --scale umh-core=10
docker-compose -f docker-compose.prod.yml up -d --scale messaging-hub=5
```

### Service Ports

| Service | HTTP | gRPC | Metrics |
|---------|------|------|---------|
| SDP Core | 8080 | 9090 | 9191 |
| UMH Core | 8081 | 9091 | 9192 |
| Messaging Hub | 8085 | 9095 | 9195 |
| Firewall | 8082 | 9092 | 9193 |
| Interactive Gateway | 8083 | 9093 | 9194 |
| Compliance | 8084 | 9094 | 9196 |

### Data Volumes

```bash
# Backup volumes
docker run --rm \
  -v vas_postgres-primary-data:/data \
  -v $(pwd)/backups:/backup \
  alpine tar czf /backup/postgres-$(date +%Y%m%d).tar.gz /data

# Restore volumes
docker run --rm \
  -v vas_postgres-primary-data:/data \
  -v $(pwd)/backups:/backup \
  alpine tar xzf /backup/postgres-20250116.tar.gz -C /
```

---

## Kubernetes Deployment

### 1. Prepare Cluster

```bash
# Create namespaces
kubectl create namespace catalyst-prod
kubectl create namespace catalyst-dev
kubectl create namespace catalyst-ci

# Create secrets
kubectl create secret generic catalyst-secrets \
  --from-literal=database-url="postgresql://catalyst:${POSTGRES_PASSWORD}@postgres:5432/catalyst" \
  --from-literal=redis-url="redis://redis-node-1:6379" \
  --from-literal=kafka-brokers="kafka:9092" \
  -n catalyst-prod

kubectl create secret docker-registry docker-credentials \
  --docker-server=ghcr.io \
  --docker-username=${GITHUB_USERNAME} \
  --docker-password=${GITHUB_TOKEN} \
  -n catalyst-prod
```

### 2. Deploy with Helm

```bash
cd infrastructure/kubernetes

# Install/Upgrade
helm upgrade --install catalyst-platform ./catalyst-platform \
  --namespace catalyst-prod \
  --values values-prod.yaml \
  --set global.image.tag=2.0.0 \
  --set global.region=us-east-1 \
  --wait \
  --timeout 15m

# Verify deployment
helm status catalyst-platform -n catalyst-prod
kubectl get pods -n catalyst-prod
kubectl get svc -n catalyst-prod
```

### 3. Configure Ingress

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: catalyst-ingress
  namespace: catalyst-prod
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  tls:
    - hosts:
        - api.catalyst.example.com
      secretName: catalyst-tls
  rules:
    - host: api.catalyst.example.com
      http:
        paths:
          - path: /api/v1/sdp
            pathType: Prefix
            backend:
              service:
                name: sdp-core
                port:
                  number: 8080
          - path: /api/v1/messaging
            pathType: Prefix
            backend:
              service:
                name: messaging-hub
                port:
                  number: 8085
```

---

## CI/CD Pipelines

### Jenkins Pipeline

#### 1. Setup Jenkins

```bash
# Install Jenkins plugins
- Kubernetes Plugin
- Docker Pipeline
- Git Plugin
- Slack Notification
- Blue Ocean

# Configure credentials
- docker-registry: Docker Hub/GHCR credentials
- k8s-credentials: Kubernetes config
- slack-webhook: Slack webhook URL
```

#### 2. Create Pipeline Job

```groovy
// Jenkins Pipeline Configuration
pipeline {
    agent any
    triggers {
        pollSCM('H/5 * * * *')  // Poll every 5 minutes
        githubPush()            // Trigger on GitHub push
    }
}
```

#### 3. Run Pipeline

```bash
# Trigger manually
curl -X POST http://jenkins.example.com/job/catalyst-pipeline/build \
  --user admin:token

# View status
curl http://jenkins.example.com/job/catalyst-pipeline/lastBuild/api/json
```

### Tekton Pipeline

#### 1. Install Tekton

```bash
# Install Tekton Pipelines
kubectl apply -f https://storage.googleapis.com/tekton-releases/pipeline/latest/release.yaml

# Install Tekton Triggers
kubectl apply -f https://storage.googleapis.com/tekton-releases/triggers/latest/release.yaml

# Install Tekton Dashboard (optional)
kubectl apply -f https://storage.googleapis.com/tekton-releases/dashboard/latest/release.yaml
```

#### 2. Deploy Pipeline

```bash
# Apply pipeline resources
kubectl apply -f .tekton/pipeline.yaml
kubectl apply -f .tekton/tasks.yaml

# Create service account
kubectl create sa tekton-triggers-sa -n catalyst-ci
kubectl create clusterrolebinding tekton-triggers-admin \
  --clusterrole=cluster-admin \
  --serviceaccount=catalyst-ci:tekton-triggers-sa
```

#### 3. Trigger Pipeline

```bash
# Manual trigger
kubectl create -f .tekton/pipelinerun.yaml

# Via webhook (GitHub)
# Configure webhook URL: http://tekton-listener.example.com
# Events: push, pull_request
```

#### 4. Monitor Pipeline

```bash
# List pipeline runs
kubectl get pipelineruns -n catalyst-ci

# View logs
tkn pipelinerun logs catalyst-pipeline-run-xxxxx -f -n catalyst-ci

# Describe run
tkn pipelinerun describe catalyst-pipeline-run-xxxxx -n catalyst-ci
```

---

## Geo-Distribution Setup

### 1. Multi-Region Architecture

```
Primary Region (us-east-1)
├── API Load Balancer
├── Services (3-5 replicas each)
├── PostgreSQL Primary + 2 Replicas
├── Redis Cluster (3 nodes)
└── Kafka Cluster (3 brokers)

Secondary Region (us-west-2)
├── API Load Balancer
├── Services (3-5 replicas each)
├── PostgreSQL Replica
├── Redis Cluster (3 nodes)
└── Kafka Mirror Cluster
```

### 2. Configure Regions

Edit `config/regions.yaml`:

```yaml
regions:
  us-east-1:
    primary: true
    endpoints:
      api: https://api-us-east-1.catalyst.example.com
  us-west-2:
    primary: false
    endpoints:
      api: https://api-us-west-2.catalyst.example.com
```

### 3. Setup Database Replication

```sql
-- On Primary (us-east-1)
CREATE USER replicator WITH REPLICATION ENCRYPTED PASSWORD 'password';
SELECT * FROM pg_create_physical_replication_slot('replica_us_west_2');

-- On Replica (us-west-2)
-- Configure postgresql.conf
primary_conninfo = 'host=primary-us-east-1 port=5432 user=replicator password=password'
primary_slot_name = 'replica_us_west_2'

-- Start replication
pg_ctl start
```

### 4. Configure Redis Sentinel

```bash
# sentinel.conf (each region)
sentinel monitor mymaster redis-1 6379 2
sentinel down-after-milliseconds mymaster 5000
sentinel parallel-syncs mymaster 1
sentinel failover-timeout mymaster 10000
```

### 5. Setup Kafka Mirroring

```bash
# MirrorMaker 2 configuration
clusters = source, target
source.bootstrap.servers = kafka-us-east-1:9092
target.bootstrap.servers = kafka-us-west-2:9092

source->target.enabled = true
source->target.topics = vas.*
```

---

## Performance Tuning

### 1. Apply OS Tuning

```bash
# Apply sysctl settings
sudo sysctl -w net.core.somaxconn=65535
sudo sysctl -w net.ipv4.tcp_max_syn_backlog=8192
sudo sysctl -w vm.swappiness=10

# Make permanent
sudo tee -a /etc/sysctl.conf <<EOF
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 8192
vm.swappiness = 10
EOF

sudo sysctl -p
```

### 2. Configure Resource Limits

```bash
# /etc/security/limits.conf
* soft nofile 1048576
* hard nofile 1048576
* soft nproc 65536
* hard nproc 65536
```

### 3. Optimize Database

```sql
-- PostgreSQL configuration
ALTER SYSTEM SET shared_buffers = '4GB';
ALTER SYSTEM SET effective_cache_size = '8GB';
ALTER SYSTEM SET maintenance_work_mem = '1GB';
ALTER SYSTEM SET work_mem = '64MB';
ALTER SYSTEM SET max_connections = 200;
SELECT pg_reload_conf();
```

### 4. Redis Optimization

```bash
# redis.conf
maxmemory 8gb
maxmemory-policy allkeys-lru
save ""  # Disable RDB for max performance (use AOF)
appendonly yes
appendfsync everysec
```

### 5. Application Tuning

```bash
# Set environment variables
export GOMAXPROCS=0  # Use all CPUs
export GOGC=100
export GOMEMLIMIT=7GiB  # Set to 80% of container limit
```

---

## Monitoring & Observability

### 1. Access Dashboards

```bash
# Grafana
kubectl port-forward svc/grafana 3000:3000 -n catalyst-prod
open http://localhost:3000

# Prometheus
kubectl port-forward svc/prometheus 9090:9090 -n catalyst-prod
open http://localhost:9090

# Jaeger
kubectl port-forward svc/jaeger 16686:16686 -n catalyst-prod
open http://localhost:16686
```

### 2. Import Grafana Dashboards

Located in `infrastructure/grafana/dashboards/`:
- `platform-overview.json`
- `service-metrics.json`
- `database-performance.json`
- `redis-cluster.json`
- `kafka-metrics.json`

### 3. Configure Alerts

```yaml
# Prometheus alert rules
groups:
  - name: catalyst
    rules:
      - alert: HighLatency
        expr: histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.05
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High P99 latency detected"

      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.01
        for: 5m
        labels:
          severity: critical
```

---

## Troubleshooting

### Common Issues

#### Service Won't Start

```bash
# Check logs
docker-compose logs -f sdp-core
kubectl logs -f deployment/sdp-core -n catalyst-prod

# Check health
curl http://localhost:8080/healthz

# Verify configuration
docker exec -it catalyst-sdp-core env
```

#### Database Connection Issues

```bash
# Test connection
psql postgresql://catalyst:password@localhost:5432/catalyst

# Check connection pool
SELECT * FROM pg_stat_activity;

# Check replication status
SELECT * FROM pg_stat_replication;
```

#### Redis Connection Issues

```bash
# Test connection
redis-cli -h localhost -p 6379 ping

# Check cluster status
redis-cli cluster info
redis-cli cluster nodes

# Monitor commands
redis-cli monitor
```

#### High Latency

```bash
# Check service metrics
curl http://localhost:9191/metrics | grep http_request_duration

# Check database slow queries
SELECT * FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10;

# Check Redis slow log
redis-cli slowlog get 10
```

#### Memory Leaks

```bash
# Profile Go application
go tool pprof http://localhost:6060/debug/pprof/heap

# Check container memory
docker stats catalyst-sdp-core

# Kubernetes memory usage
kubectl top pods -n catalyst-prod
```

---

## Performance Testing

### Load Testing with K6

```bash
# Install k6
brew install k6  # macOS
# or
sudo apt install k6  # Ubuntu

# Run load test
k6 run tests/performance/load-test.js

# Run with custom parameters
k6 run --vus 1000 --duration 10m tests/performance/load-test.js
```

### Expected Performance

| Metric | Target | Measured |
|--------|--------|----------|
| Inbound TPS | 100,000 | TBD |
| Outbound TPS | 100,000 | TBD |
| P50 Latency | <20ms | TBD |
| P95 Latency | <40ms | TBD |
| P99 Latency | <50ms | TBD |
| Error Rate | <0.01% | TBD |

---

## Security

### SSL/TLS Configuration

```bash
# Generate certificates
openssl req -x509 -nodes -days 365 -newkey rsa:4096 \
  -keyout catalyst.key -out catalyst.crt

# Install cert-manager
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml

# Create Let's Encrypt issuer
kubectl apply -f infrastructure/kubernetes/cert-issuer.yaml
```

### Secrets Management

```bash
# Using sealed-secrets
kubectl apply -f https://github.com/bitnami-labs/sealed-secrets/releases/download/v0.24.0/controller.yaml

# Seal secret
kubeseal --format yaml < secret.yaml > sealed-secret.yaml
kubectl apply -f sealed-secret.yaml
```

---

## Backup & Recovery

### Database Backup

```bash
# Full backup
pg_basebackup -h localhost -D /backups/full -U replicator -v -P --wal-method=stream

# Logical backup
pg_dump -h localhost -U catalyst -d catalyst -F c -f catalyst-$(date +%Y%m%d).dump

# Restore
pg_restore -h localhost -U catalyst -d catalyst catalyst-20250116.dump
```

### Redis Backup

```bash
# RDB snapshot
redis-cli BGSAVE

# AOF backup
cp /data/appendonly.aof /backups/appendonly-$(date +%Y%m%d).aof
```

---

## Support

- **Documentation**: [README.md](README.md)
- **Issues**: Create GitHub Issue
- **Email**: support@catalyst.example.com

---

**Version**: 2.0.0
**Last Updated**: 2025-11-16
