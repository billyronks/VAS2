# Next-Generation SMSC / USSD Gateway Architecture

This repository packages a Go-based backend and React frontend that reimplements the PAiCore SMSC feature set with a focus on extreme concurrency, multitenancy, and integrated security. The design targets **100,000 TPS** per instance while remaining horizontally scalable.

## Core Components

| Layer | Description |
|-------|-------------|
| **Ingress Connectors** | Protocol adapters for SMPP, HTTP/HTTPS, SIGTRAN, and USSD. They normalize traffic into the internal message format and feed the worker pipeline. |
| **Concurrency Pipeline** | Lock-free queue with configurable worker pool (default 512 workers, 131K queue depth). Stages are chainable handlers (firewall, rate-limit, SCE, SDP). |
| **SMSC Firewall** | Rule engine with block/allow/flag actions, tenant scoping, content filters, anomaly detection hooks, and observability counters. |
| **Service Creation Environment (SCE)** | Template-driven service onboarding for partners. Supports sandbox TTLs and per-tenant deployments. |
| **Service Delivery Platform (SDP)** | Workflow orchestrator layering charging, billing, notification, and campaign logic onto approved messages. |
| **Delivery Adapters** | Pluggable egress connectors (HTTP stub provided) for interworking with downstream SMSCs and partner callbacks. |
| **Operator Portal** | React dashboard offering throughput, firewall, and tenant insights. |

## Multitenancy & Partner Enablement

- Tenant metadata is enforced in the rate limiter and firewall stages.
- Provisioning API endpoints are planned for partner onboarding, API key generation, and per-tenant routing.
- SCE templates allow partners to roll out services (SMS, USSD, notifications) without engineering involvement.

## High-Performance Strategies

1. **Worker Pools** – 512 Go routines with backpressure to sustain 100k TPS.
2. **Batch Capabilities** – Pipeline allows batch handlers for SIGTRAN or SMPP batching.
3. **Cache Layers** – Redis cluster configuration ready for routing and firewall caches.
4. **Observability** – Hooks for Prometheus and Jaeger; TPS counter utility for dashboards.
5. **Extensibility** – Add Kafka/NATS for distributed queueing, integrate eBPF-based packet inspection for SIGTRAN.

## SDP Integration Suggestions

- Deploy the SDP orchestrator as a microservice exposing workflow APIs; integrate with billing (OCS), campaign management, and subscriber databases.
- Use message metadata to embed workflow context so downstream connectors can charge or personalize content.
- Align with TM Forum APIs for partner-facing provisioning and lifecycle management.

## SMSC Firewall Highlights

- **Content Filtering** – Use `firewall.PolicyEngine` to inspect payloads, plug advanced ML/NLP classifiers.
- **Rate Enforcement** – `security.RateLimiter` ensures per-tenant TPS budgets.
- **Geo-Fencing & Signatures** – Extend rule metadata to incorporate IP geolocation and signature validation for HTTP integrations.
- **Integration** – Expose REST/WebSocket endpoints to the frontend for real-time monitoring and control.

## Next Steps

1. Flesh out SMPP & SIGTRAN connectors with production libraries and failover logic.
2. Connect PostgreSQL/Redis for persistence and distributed coordination.
3. Build management APIs for tenant provisioning, rule management, and reporting.
4. Harden the deployment with Docker/Kubernetes manifests, TLS, and secrets rotation.
5. Add automated performance test harness (e.g., Locust, k6) to validate the 100k TPS goal.

