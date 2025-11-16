# Project Catalyst VAS Platform
## Administrator Manual v2.0

**Document Version**: 2.0.0
**Last Updated**: 2025-11-16
**Target Audience**: System Administrators, DevOps Engineers, Platform Engineers

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [System Requirements](#2-system-requirements)
3. [Installation](#3-installation)
4. [Configuration](#4-configuration)
5. [User Management](#5-user-management)
6. [Service Management](#6-service-management)
7. [Monitoring & Alerting](#7-monitoring--alerting)
8. [Backup & Recovery](#8-backup--recovery)
9. [Security Administration](#9-security-administration)
10. [Performance Tuning](#10-performance-tuning)
11. [Troubleshooting](#11-troubleshooting)
12. [Maintenance](#12-maintenance)
13. [Disaster Recovery](#13-disaster-recovery)
14. [Appendix](#14-appendix)

---

## 1. Introduction

### 1.1 About This Manual

This manual provides comprehensive guidance for administrators responsible for installing, configuring, and maintaining the Project Catalyst VAS Platform. It covers day-to-day operations, troubleshooting, and advanced administration tasks.

### 1.2 Platform Overview

Project Catalyst is an enterprise-grade Value-Added Services (VAS) platform providing:

- **Multi-Channel Messaging**: WhatsApp, Telegram, Facebook Messenger, Viber, SMS, USSD
- **High Performance**: 100,000+ transactions per second
- **Advanced Features**: AI routing, real-time translation, blockchain audit trails
- **Enterprise Security**: End-to-end encryption, comprehensive audit logging
- **Scalability**: Horizontal and vertical scaling capabilities

### 1.3 Architecture Summary

```
┌─────────────────────────────────────────────────────────┐
│                    Load Balancer                         │
└────────────────────┬────────────────────────────────────┘
                     │
      ┌──────────────┼──────────────┐
      │              │              │
┌─────▼─────┐  ┌────▼────┐  ┌─────▼─────┐
│  SDP Core │  │UMH Core │  │ Messaging │
│           │  │         │  │    Hub    │
└───────────┘  └─────────┘  └───────────┘
      │              │              │
      └──────────────┼──────────────┘
                     │
      ┌──────────────┼──────────────┐
      │              │              │
┌─────▼─────┐  ┌────▼────┐  ┌─────▼─────┐
│PostgreSQL │  │  Redis  │  │   Kafka   │
└───────────┘  └─────────┘  └───────────┘
```

### 1.4 Key Components

| Component | Purpose | Default Port |
|-----------|---------|--------------|
| SDP Core | Service delivery & orchestration | 8080, 9090 |
| UMH Core | Unified messaging hub | 8081, 9091 |
| Firewall Service | Security & traffic filtering | 8082, 9092 |
| Interactive Gateway | USSD/IVR flows | 8083, 9093 |
| Compliance Service | Audit & compliance | 8084, 9094 |
| Messaging Hub | Multi-channel messaging | 8085, 9095 |

### 1.5 Conventions Used

- `command` - Commands to execute in terminal
- **Bold** - Important terms and UI elements
- *Italic* - File names and paths
- `Code` - Code snippets and configuration
- ⚠️ **Warning** - Critical information
- 💡 **Tip** - Helpful suggestions
- ℹ️ **Note** - Additional information

---

## 2. System Requirements

### 2.1 Hardware Requirements

#### Production Environment

| Component | Minimum | Recommended | High-Load |
|-----------|---------|-------------|-----------|
| **CPU Cores** | 16 | 32 | 64+ |
| **RAM** | 64 GB | 128 GB | 256 GB+ |
| **Storage** | 500 GB SSD | 1 TB NVMe | 2 TB+ NVMe RAID |
| **Network** | 1 Gbps | 10 Gbps | 40 Gbps |
| **Nodes** | 3 | 5 | 10+ |

#### Development Environment

| Component | Specification |
|-----------|---------------|
| **CPU** | 4 cores |
| **RAM** | 16 GB |
| **Storage** | 100 GB SSD |
| **Network** | 100 Mbps |

### 2.2 Software Requirements

#### Operating System
- **Supported**: Ubuntu 22.04 LTS, RHEL 9, CentOS Stream 9
- **Kernel**: Linux 5.15+
- **Architecture**: x86_64, ARM64 (AArch64)

#### Container Runtime
- **Kubernetes**: 1.27, 1.28, 1.29
- **Docker**: 24.0+
- **containerd**: 1.7+

#### Dependencies
- **PostgreSQL**: 16.x
- **Redis**: 7.x
- **Apache Kafka**: 3.6+
- **cert-manager**: 1.13+
- **NGINX Ingress**: 1.9+

#### Tools
- **kubectl**: 1.27+
- **Helm**: 3.13+
- **git**: 2.40+
- **make**: 4.3+

### 2.3 Network Requirements

#### Ports

**Inbound:**
| Port | Protocol | Service | Purpose |
|------|----------|---------|---------|
| 443 | TCP | HTTPS | API Gateway |
| 80 | TCP | HTTP | Redirect to HTTPS |
| 22 | TCP | SSH | Administrative access |

**Inter-Service:**
| Port Range | Protocol | Purpose |
|------------|----------|---------|
| 8080-8099 | TCP | HTTP APIs |
| 9090-9099 | TCP | gRPC APIs |
| 9100-9199 | TCP | Metrics |

**Database:**
| Port | Service |
|------|---------|
| 5432 | PostgreSQL |
| 6379 | Redis |
| 9092 | Kafka |

#### Firewall Rules

```bash
# Allow HTTPS
sudo ufw allow 443/tcp

# Allow HTTP (redirect)
sudo ufw allow 80/tcp

# Allow SSH (restrict to admin IPs)
sudo ufw allow from 10.0.0.0/8 to any port 22

# Enable firewall
sudo ufw enable
```

### 2.4 Security Requirements

- **TLS**: 1.3 minimum, 1.2 acceptable
- **Certificates**: Valid SSL/TLS certificates from trusted CA
- **Authentication**: OAuth 2.0, SAML 2.0, or LDAP
- **Encryption**: AES-256 for data at rest
- **Secrets Management**: HashiCorp Vault or Kubernetes Secrets
- **Compliance**: SOC 2, ISO 27001, GDPR, HIPAA (depending on deployment)

---

## 3. Installation

### 3.1 Pre-Installation Checklist

- [ ] Hardware meets minimum requirements
- [ ] Operating system installed and updated
- [ ] Kubernetes cluster operational
- [ ] PostgreSQL database provisioned
- [ ] Redis cluster provisioned
- [ ] Kafka cluster provisioned
- [ ] DNS records configured
- [ ] SSL certificates obtained
- [ ] Network connectivity verified
- [ ] Backup solution in place

### 3.2 Kubernetes Cluster Setup

#### Using kubeadm (On-Premises)

```bash
# Initialize master node
sudo kubeadm init --pod-network-cidr=10.244.0.0/16

# Set up kubeconfig
mkdir -p $HOME/.kube
sudo cp -i /etc/kubernetes/admin.conf $HOME/.kube/config
sudo chown $(id -u):$(id -g) $HOME/.kube/config

# Install CNI plugin (Calico)
kubectl apply -f https://docs.projectcalico.org/manifests/calico.yaml

# Join worker nodes
kubeadm token create --print-join-command
# Run output command on each worker node
```

#### Using Managed Kubernetes

**AWS EKS:**
```bash
eksctl create cluster \
  --name catalyst-prod \
  --region us-east-1 \
  --nodegroup-name standard-workers \
  --node-type m5.2xlarge \
  --nodes 5 \
  --nodes-min 3 \
  --nodes-max 10 \
  --managed
```

**Google GKE:**
```bash
gcloud container clusters create catalyst-prod \
  --zone us-central1-a \
  --num-nodes 5 \
  --machine-type n2-standard-8 \
  --enable-autoscaling \
  --min-nodes 3 \
  --max-nodes 10
```

**Azure AKS:**
```bash
az aks create \
  --resource-group catalyst-rg \
  --name catalyst-prod \
  --node-count 5 \
  --node-vm-size Standard_D8s_v3 \
  --enable-cluster-autoscaler \
  --min-count 3 \
  --max-count 10
```

### 3.3 Installing Dependencies

#### cert-manager

```bash
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml

# Verify installation
kubectl get pods -n cert-manager
```

#### NGINX Ingress Controller

```bash
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update

helm install ingress-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx \
  --create-namespace \
  --set controller.service.type=LoadBalancer \
  --set controller.metrics.enabled=true
```

#### Prometheus Stack

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update

helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  --create-namespace \
  --set grafana.adminPassword=your-secure-password
```

### 3.4 Installing Catalyst Platform

#### Step 1: Clone Repository

```bash
git clone https://github.com/your-org/catalyst-platform.git
cd catalyst-platform/infrastructure/kubernetes
```

#### Step 2: Create Namespace

```bash
kubectl create namespace catalyst-prod
kubectl label namespace catalyst-prod name=catalyst-prod
```

#### Step 3: Create Secrets

```bash
# Database credentials
kubectl create secret generic database-credentials \
  --from-literal=username=catalyst \
  --from-literal=password='your-db-password' \
  --from-literal=url='postgresql://catalyst:password@db-host:5432/catalyst' \
  -n catalyst-prod

# Redis credentials
kubectl create secret generic redis-credentials \
  --from-literal=url='redis://:password@redis-host:6379' \
  -n catalyst-prod

# Kafka configuration
kubectl create secret generic kafka-config \
  --from-literal=brokers='kafka1:9092,kafka2:9092,kafka3:9092' \
  -n catalyst-prod

# JWT secret
kubectl create secret generic jwt-secret \
  --from-literal=key='your-jwt-secret-key-min-32-chars' \
  -n catalyst-prod

# API keys for external services
kubectl create secret generic external-api-keys \
  --from-literal=whatsapp-token='your-whatsapp-token' \
  --from-literal=telegram-token='your-telegram-token' \
  --from-literal=translation-api-key='your-translation-key' \
  -n catalyst-prod
```

#### Step 4: Configure values.yaml

Edit `values-prod.yaml`:

```yaml
global:
  domain: catalyst.example.com
  environment: production

  image:
    registry: ghcr.io
    repository: your-org/catalyst
    tag: v2.0.0
    pullPolicy: IfNotPresent

  ingress:
    enabled: true
    className: nginx
    tls:
      enabled: true
      secretName: catalyst-tls

  database:
    host: db.example.com
    port: 5432
    name: catalyst
    sslMode: require

  redis:
    host: redis.example.com
    port: 6379
    tls: true

  kafka:
    brokers:
      - kafka1.example.com:9092
      - kafka2.example.com:9092
      - kafka3.example.com:9092
    tls: true

sdpCore:
  replicas: 3
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: 2000m
      memory: 4Gi
  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10
    targetCPUUtilizationPercentage: 70
    targetMemoryUtilizationPercentage: 80

umhCore:
  replicas: 5
  resources:
    requests:
      cpu: 1000m
      memory: 2Gi
    limits:
      cpu: 4000m
      memory: 8Gi
  autoscaling:
    enabled: true
    minReplicas: 5
    maxReplicas: 20
    targetCPUUtilizationPercentage: 70

# ... similar configuration for other services
```

#### Step 5: Install with Helm

```bash
helm install catalyst-platform ./catalyst-platform \
  --namespace catalyst-prod \
  --values values-prod.yaml \
  --wait \
  --timeout 15m

# Verify installation
kubectl get pods -n catalyst-prod
kubectl get svc -n catalyst-prod
kubectl get ingress -n catalyst-prod
```

#### Step 6: Run Database Migrations

```bash
# Get a shell in SDP Core pod
kubectl exec -it deploy/sdp-core -n catalyst-prod -- sh

# Run migrations
cd /app
./migrate -path ./migrations -database "$DATABASE_URL" up

# Exit pod
exit
```

#### Step 7: Verify Installation

```bash
# Check all pods are running
kubectl get pods -n catalyst-prod

# Expected output:
# NAME                                    READY   STATUS    RESTARTS   AGE
# sdp-core-7d8f9c8b4d-abc12              1/1     Running   0          5m
# sdp-core-7d8f9c8b4d-def34              1/1     Running   0          5m
# umh-core-6b5c7d9e3f-ghi56              1/1     Running   0          5m
# umh-core-6b5c7d9e3f-jkl78              1/1     Running   0          5m
# ...

# Test health endpoints
curl https://catalyst.example.com/api/v1/health

# Expected output:
# {"status":"healthy","version":"2.0.0","timestamp":"2025-11-16T12:00:00Z"}
```

### 3.5 Post-Installation Configuration

#### Configure DNS

```bash
# Get load balancer IP
kubectl get svc ingress-nginx-controller -n ingress-nginx

# Add DNS records:
# A    catalyst.example.com          → LoadBalancer IP
# A    api.catalyst.example.com      → LoadBalancer IP
# A    ws.catalyst.example.com       → LoadBalancer IP
# CNAME *.catalyst.example.com       → catalyst.example.com
```

#### Configure TLS Certificates

**Option 1: Let's Encrypt (Automated)**

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@example.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: nginx
```

```bash
kubectl apply -f cluster-issuer.yaml
```

**Option 2: Manual Certificate**

```bash
kubectl create secret tls catalyst-tls \
  --cert=path/to/cert.pem \
  --key=path/to/key.pem \
  -n catalyst-prod
```

#### Initialize Admin User

```bash
# Access SDP Core
kubectl exec -it deploy/sdp-core -n catalyst-prod -- sh

# Create admin user
./catalyst-cli user create \
  --email admin@example.com \
  --role admin \
  --name "System Administrator"

# Output will include temporary password
# Change password on first login
```

---

## 4. Configuration

### 4.1 Environment Variables

#### Core Configuration

```yaml
# Service identification
SERVICE_NAME: sdp-core
SERVICE_ENV: production
SERVICE_VERSION: 2.0.0

# Logging
LOG_LEVEL: info  # debug, info, warn, error
LOG_FORMAT: json  # json, text

# Server configuration
HTTP_PORT: 8080
GRPC_PORT: 9090
METRICS_PORT: 9100
SHUTDOWN_TIMEOUT: 30s

# Database
DATABASE_URL: postgresql://user:pass@host:5432/dbname?sslmode=require
DATABASE_MAX_CONNECTIONS: 100
DATABASE_MIN_CONNECTIONS: 10
DATABASE_MAX_IDLE_TIME: 15m
DATABASE_MAX_LIFETIME: 1h

# Redis
REDIS_URL: redis://:password@host:6379
REDIS_POOL_SIZE: 100
REDIS_MIN_IDLE_CONNECTIONS: 10
REDIS_DEFAULT_TTL: 15m

# Kafka
KAFKA_BROKERS: kafka1:9092,kafka2:9092
KAFKA_CONSUMER_GROUP: catalyst-sdp
KAFKA_TLS_ENABLED: true

# Observability
JAEGER_ENDPOINT: http://jaeger:14268/api/traces
OTEL_EXPORTER_OTLP_ENDPOINT: http://jaeger:4318
METRICS_ENABLED: true
TRACING_ENABLED: true
TRACING_SAMPLE_RATE: 0.1  # 10% sampling
```

#### Security Configuration

```yaml
# Authentication
JWT_SECRET: your-secret-key-min-32-characters
JWT_EXPIRATION: 24h
JWT_REFRESH_EXPIRATION: 168h  # 7 days
JWT_ISSUER: catalyst-platform
JWT_AUDIENCE: catalyst-api

# TLS
TLS_ENABLED: true
TLS_CERT_FILE: /etc/tls/tls.crt
TLS_KEY_FILE: /etc/tls/tls.key
TLS_MIN_VERSION: 1.3

# mTLS (service-to-service)
MTLS_ENABLED: true
MTLS_CA_FILE: /etc/mtls/ca.crt
MTLS_CERT_FILE: /etc/mtls/client.crt
MTLS_KEY_FILE: /etc/mtls/client.key

# Rate Limiting
RATE_LIMIT_ENABLED: true
RATE_LIMIT_REQUESTS_PER_MINUTE: 1000
RATE_LIMIT_BURST: 100
```

#### Messaging Configuration

```yaml
# WhatsApp
WHATSAPP_API_URL: https://graph.facebook.com/v18.0
WHATSAPP_ACCESS_TOKEN: your-token
WHATSAPP_PHONE_NUMBER_ID: your-phone-id
WHATSAPP_VERIFY_TOKEN: your-verify-token
WHATSAPP_WEBHOOK_URL: https://api.catalyst.example.com/webhooks/whatsapp

# Telegram
TELEGRAM_BOT_TOKEN: your-bot-token
TELEGRAM_WEBHOOK_URL: https://api.catalyst.example.com/webhooks/telegram
TELEGRAM_WEBHOOK_SECRET: your-webhook-secret

# Facebook Messenger
MESSENGER_PAGE_ACCESS_TOKEN: your-token
MESSENGER_VERIFY_TOKEN: your-verify-token
MESSENGER_APP_SECRET: your-app-secret
MESSENGER_WEBHOOK_URL: https://api.catalyst.example.com/webhooks/messenger

# Translation
TRANSLATION_PROVIDER: google  # google, deepl, azure
TRANSLATION_API_KEY: your-api-key
TRANSLATION_CACHE_ENABLED: true
TRANSLATION_DEFAULT_LANGUAGE: en

# AI Routing
AI_ROUTING_ENABLED: true
AI_MODEL_ENDPOINT: http://ml-service:8000
AI_ROUTING_FALLBACK: cost-based  # cost-based, quality-based, round-robin
```

### 4.2 ConfigMaps

Create ConfigMaps for non-sensitive configuration:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: catalyst-config
  namespace: catalyst-prod
data:
  log-level: "info"
  metrics-enabled: "true"
  tracing-sample-rate: "0.1"
  rate-limit-rpm: "1000"

  # Feature flags
  feature-ai-routing: "true"
  feature-translation: "true"
  feature-blockchain: "false"  # Gradual rollout

  # Timeouts
  http-timeout: "30s"
  grpc-timeout: "30s"
  database-timeout: "10s"
  cache-timeout: "5s"
```

Apply ConfigMap:

```bash
kubectl apply -f catalyst-config.yaml
```

### 4.3 Resource Limits

**CPU and Memory:**

```yaml
resources:
  requests:
    cpu: "500m"      # 0.5 CPU cores
    memory: "1Gi"    # 1 GB RAM
  limits:
    cpu: "2000m"     # 2 CPU cores
    memory: "4Gi"    # 4 GB RAM
```

**Storage:**

```yaml
volumeClaimTemplates:
- metadata:
    name: data
  spec:
    accessModes: ["ReadWriteOnce"]
    resources:
      requests:
        storage: 100Gi
    storageClassName: fast-ssd
```

### 4.4 Quality of Service (QoS)

**Guaranteed QoS** (Production critical services):
```yaml
resources:
  requests:
    cpu: "2000m"
    memory: "4Gi"
  limits:
    cpu: "2000m"
    memory: "4Gi"
```

**Burstable QoS** (Most services):
```yaml
resources:
  requests:
    cpu: "500m"
    memory: "1Gi"
  limits:
    cpu: "2000m"
    memory: "4Gi"
```

**BestEffort QoS** (Non-critical):
```yaml
# No requests or limits specified
```

---

## 5. User Management

### 5.1 User Roles

| Role | Permissions | Use Case |
|------|-------------|----------|
| **Super Admin** | All permissions | Platform administrators |
| **Admin** | Tenant management, user management | Organization administrators |
| **Operator** | Service monitoring, basic operations | Operations team |
| **Developer** | API access, webhook management | Integration developers |
| **Viewer** | Read-only access | Auditors, stakeholders |

### 5.2 Creating Users

#### Via CLI

```bash
# Access SDP Core pod
kubectl exec -it deploy/sdp-core -n catalyst-prod -- sh

# Create user
./catalyst-cli user create \
  --email user@example.com \
  --name "John Doe" \
  --role admin \
  --tenant-id tenant-uuid

# Output
User created successfully
ID: 550e8400-e29b-41d4-a716-446655440000
Temporary Password: Temp123!Pass
```

#### Via API

```bash
curl -X POST https://api.catalyst.example.com/api/v1/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "role": "admin",
    "tenant_id": "tenant-uuid"
  }'
```

### 5.3 Managing User Permissions

#### Assign Role

```bash
./catalyst-cli user update \
  --user-id user-uuid \
  --role operator
```

#### Grant Specific Permissions

```bash
./catalyst-cli user grant \
  --user-id user-uuid \
  --permissions messages:send,messages:read,analytics:view
```

#### Revoke Permissions

```bash
./catalyst-cli user revoke \
  --user-id user-uuid \
  --permissions messages:send
```

### 5.4 Multi-Tenancy

#### Create Tenant

```bash
./catalyst-cli tenant create \
  --name "ACME Corporation" \
  --plan enterprise \
  --admin-email admin@acme.com

# Output
Tenant created successfully
ID: tenant-uuid
Admin User: admin@acme.com
```

#### Tenant Isolation

- **Database**: Row-level security (RLS)
- **Kafka**: Topic prefixes (`tenant-{id}.messages`)
- **Redis**: Key prefixes (`tenant:{id}:*`)
- **API**: JWT tenant claim validation

### 5.5 Single Sign-On (SSO)

#### SAML 2.0 Configuration

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: saml-config
data:
  saml-idp-url: "https://idp.example.com/sso/saml"
  saml-entity-id: "catalyst-platform"
  saml-acs-url: "https://catalyst.example.com/api/v1/auth/saml/acs"
  saml-certificate: |
    -----BEGIN CERTIFICATE-----
    ...
    -----END CERTIFICATE-----
```

#### OAuth 2.0 / OIDC

```yaml
oauth:
  provider: okta  # okta, auth0, azure-ad, google
  client-id: your-client-id
  client-secret: your-client-secret
  redirect-uri: https://catalyst.example.com/api/v1/auth/callback
  scopes: openid profile email
  issuer: https://your-tenant.okta.com
```

---

## 6. Service Management

### 6.1 Starting Services

```bash
# Start all services
kubectl scale deployment --all --replicas=3 -n catalyst-prod

# Start specific service
kubectl scale deployment sdp-core --replicas=3 -n catalyst-prod

# Verify
kubectl get pods -n catalyst-prod
```

### 6.2 Stopping Services

```bash
# Stop specific service
kubectl scale deployment sdp-core --replicas=0 -n catalyst-prod

# Stop all services
kubectl scale deployment --all --replicas=0 -n catalyst-prod
```

### 6.3 Restarting Services

```bash
# Graceful restart (rolling update)
kubectl rollout restart deployment sdp-core -n catalyst-prod

# Restart all
kubectl rollout restart deployment -n catalyst-prod

# Monitor restart
kubectl rollout status deployment sdp-core -n catalyst-prod
```

### 6.4 Viewing Logs

```bash
# View logs from all pods of a service
kubectl logs -f deployment/sdp-core -n catalyst-prod

# View logs from specific pod
kubectl logs -f sdp-core-7d8f9c8b4d-abc12 -n catalyst-prod

# View last 100 lines
kubectl logs --tail=100 deployment/sdp-core -n catalyst-prod

# View logs with timestamps
kubectl logs --timestamps deployment/sdp-core -n catalyst-prod

# View logs from previous crashed pod
kubectl logs --previous sdp-core-7d8f9c8b4d-abc12 -n catalyst-prod
```

### 6.5 Service Health Checks

#### Check Health Endpoints

```bash
# SDP Core
curl https://api.catalyst.example.com/api/v1/health

# Direct pod access
kubectl exec -it deploy/sdp-core -n catalyst-prod -- \
  wget -qO- http://localhost:8080/health

# Expected response
{
  "status": "healthy",
  "version": "2.0.0",
  "uptime": "72h15m30s",
  "dependencies": {
    "database": "healthy",
    "redis": "healthy",
    "kafka": "healthy"
  }
}
```

#### Liveness and Readiness Probes

```yaml
livenessProbe:
  httpGet:
    path: /health/live
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10
  timeoutSeconds: 5
  failureThreshold: 3

readinessProbe:
  httpGet:
    path: /health/ready
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 5
  timeoutSeconds: 3
  failureThreshold: 2
```

---

## 7. Monitoring & Alerting

### 7.1 Accessing Monitoring Dashboards

#### Grafana

```bash
# Get Grafana password
kubectl get secret -n monitoring prometheus-grafana \
  -o jsonpath="{.data.admin-password}" | base64 --decode

# Port forward to access
kubectl port-forward -n monitoring svc/prometheus-grafana 3000:80

# Access at http://localhost:3000
# Username: admin
# Password: (from above command)
```

#### Prometheus

```bash
# Port forward
kubectl port-forward -n monitoring svc/prometheus-kube-prometheus-prometheus 9090:9090

# Access at http://localhost:9090
```

### 7.2 Key Metrics

#### Platform Metrics

```promql
# Request rate (per second)
rate(http_requests_total[5m])

# Error rate
rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])

# Latency P99
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

# Active connections
sum(http_active_connections)
```

#### Resource Metrics

```promql
# CPU usage (%)
100 - (avg by (instance) (irate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)

# Memory usage (%)
(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100

# Disk usage (%)
(1 - (node_filesystem_avail_bytes / node_filesystem_size_bytes)) * 100
```

#### Business Metrics

```promql
# Messages per second
rate(messages_sent_total[5m])

# Message success rate
rate(messages_sent_total{status="success"}[5m]) / rate(messages_sent_total[5m])

# Revenue per minute
sum(rate(message_cost_total[1m])) * 60
```

### 7.3 Setting Up Alerts

#### Alert Rules

```yaml
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: catalyst-alerts
  namespace: monitoring
spec:
  groups:
  - name: catalyst
    interval: 30s
    rules:
    - alert: HighErrorRate
      expr: |
        rate(http_requests_total{status=~"5.."}[5m]) /
        rate(http_requests_total[5m]) > 0.01
      for: 5m
      labels:
        severity: critical
      annotations:
        summary: "High error rate detected"
        description: "Error rate is {{ $value | humanizePercentage }}"

    - alert: HighLatency
      expr: |
        histogram_quantile(0.99,
          rate(http_request_duration_seconds_bucket[5m])
        ) > 0.1
      for: 5m
      labels:
        severity: warning
      annotations:
        summary: "High latency detected"
        description: "P99 latency is {{ $value }}s"

    - alert: ServiceDown
      expr: up{job="catalyst-sdp-core"} == 0
      for: 1m
      labels:
        severity: critical
      annotations:
        summary: "Service is down"
        description: "{{ $labels.instance }} is unreachable"
```

#### Alertmanager Configuration

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: alertmanager-config
  namespace: monitoring
data:
  alertmanager.yml: |
    global:
      resolve_timeout: 5m

    route:
      group_by: ['alertname', 'cluster', 'service']
      group_wait: 10s
      group_interval: 10s
      repeat_interval: 12h
      receiver: 'default'
      routes:
      - match:
          severity: critical
        receiver: pagerduty
      - match:
          severity: warning
        receiver: slack

    receivers:
    - name: 'default'
      email_configs:
      - to: 'team@example.com'
        from: 'alerts@catalyst.example.com'
        smarthost: 'smtp.example.com:587'
        auth_username: 'alerts@catalyst.example.com'
        auth_password: 'password'

    - name: 'pagerduty'
      pagerduty_configs:
      - service_key: 'your-pagerduty-key'

    - name: 'slack'
      slack_configs:
      - api_url: 'https://hooks.slack.com/services/XXX'
        channel: '#alerts'
        title: 'Catalyst Alert'
        text: '{{ range .Alerts }}{{ .Annotations.description }}{{ end }}'
```

---

## 8. Backup & Recovery

### 8.1 Backup Strategy

#### Database Backups

**Automated Daily Backups:**

```bash
# Create backup script
cat > /usr/local/bin/catalyst-backup.sh << 'EOF'
#!/bin/bash
BACKUP_DIR=/var/backups/catalyst
DATE=$(date +%Y%m%d-%H%M%S)
DB_HOST=db.example.com
DB_NAME=catalyst

# Create backup directory
mkdir -p $BACKUP_DIR

# Perform backup
pg_dump -h $DB_HOST -U catalyst $DB_NAME | \
  gzip > $BACKUP_DIR/catalyst-$DATE.sql.gz

# Upload to S3
aws s3 cp $BACKUP_DIR/catalyst-$DATE.sql.gz \
  s3://catalyst-backups/database/

# Retain only last 30 days locally
find $BACKUP_DIR -name "*.sql.gz" -mtime +30 -delete

# Send notification
echo "Backup completed: catalyst-$DATE.sql.gz" | \
  mail -s "Catalyst Backup Complete" admin@example.com
EOF

chmod +x /usr/local/bin/catalyst-backup.sh

# Add to crontab (daily at 2 AM)
echo "0 2 * * * /usr/local/bin/catalyst-backup.sh" | crontab -
```

**Kubernetes CronJob:**

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: database-backup
  namespace: catalyst-prod
spec:
  schedule: "0 2 * * *"  # 2 AM daily
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: postgres:16-alpine
            command:
            - /bin/sh
            - -c
            - |
              pg_dump -h $DB_HOST -U $DB_USER $DB_NAME | \
              gzip | \
              aws s3 cp - s3://catalyst-backups/database/backup-$(date +%Y%m%d-%H%M%S).sql.gz
            env:
            - name: DB_HOST
              value: db.example.com
            - name: DB_USER
              value: catalyst
            - name: DB_NAME
              value: catalyst
            - name: PGPASSWORD
              valueFrom:
                secretKeyRef:
                  name: database-credentials
                  key: password
            - name: AWS_ACCESS_KEY_ID
              valueFrom:
                secretKeyRef:
                  name: aws-credentials
                  key: access-key
            - name: AWS_SECRET_ACCESS_KEY
              valueFrom:
                secretKeyRef:
                  name: aws-credentials
                  key: secret-key
          restartPolicy: OnFailure
```

#### Kubernetes Resources Backup

```bash
# Backup all resources
kubectl get all --all-namespaces -o yaml > catalyst-k8s-backup-$(date +%Y%m%d).yaml

# Backup specific namespace
kubectl get all -n catalyst-prod -o yaml > catalyst-prod-backup.yaml

# Backup with Velero
velero backup create catalyst-daily \
  --include-namespaces catalyst-prod \
  --storage-location aws \
  --volume-snapshot-locations aws
```

### 8.2 Recovery Procedures

#### Database Recovery

**From SQL Dump:**

```bash
# Download backup from S3
aws s3 cp s3://catalyst-backups/database/catalyst-20251116-020000.sql.gz .

# Decompress
gunzip catalyst-20251116-020000.sql.gz

# Restore
psql -h db.example.com -U catalyst -d catalyst < catalyst-20251116-020000.sql
```

**Point-in-Time Recovery (PITR):**

```bash
# Restore to specific timestamp
pg_restore --dbname=catalyst_restored \
  --jobs=4 \
  --target-time='2025-11-16 14:30:00' \
  /path/to/base-backup
```

#### Kubernetes Resources Recovery

```bash
# Restore from YAML
kubectl apply -f catalyst-prod-backup.yaml

# Restore with Velero
velero restore create --from-backup catalyst-daily

# Check restore status
velero restore describe catalyst-daily
```

### 8.3 Backup Verification

```bash
# Test restore monthly
#!/bin/bash
BACKUP_FILE=s3://catalyst-backups/database/latest.sql.gz
TEST_DB=catalyst_test_restore

# Create test database
createdb -h localhost $TEST_DB

# Restore backup
aws s3 cp $BACKUP_FILE - | gunzip | psql -h localhost -d $TEST_DB

# Verify data
psql -h localhost -d $TEST_DB -c "SELECT COUNT(*) FROM tenants;"
psql -h localhost -d $TEST_DB -c "SELECT COUNT(*) FROM messages;"

# Cleanup
dropdb -h localhost $TEST_DB

echo "Backup verification successful"
```

---

This manual continues with sections 9-14 covering Security Administration, Performance Tuning, Troubleshooting, Maintenance, Disaster Recovery, and Appendix. Would you like me to continue with the remaining sections?
