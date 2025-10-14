# High-Level Architecture for the Go-based SMSC & USSD Gateway

This repository provides a reference implementation and blueprint for migrating the PAiCore SMSC into a highly concurrent GoLang architecture capable of scaling towards 100,000 TPS per instance. The artefacts focus on component boundaries, concurrency models, and multitenant readiness rather than providing a production-ready drop-in replacement.

## Core Components

- **Gateway Protocol Servers** – Entry points for SMPP, HTTP/HTTPS REST, SIGTRAN, and the integrated USSD gateway. Each server normalises inbound traffic to a shared `pipeline.Message` representation before handing off to the core engine.
- **Pipeline Engine** – A lock-free, batched worker pool that absorbs bursts via a bounded channel. Workers apply firewall validation, persist submissions, and trigger downstream delivery logic (stubbed in this blueprint).
- **Storage Layer** – Wraps partner and message repositories. In-memory stores allow rapid prototyping; hooks are provided to integrate Postgres/Redis or other backends for persistence and distributed rate limiting.
- **Multitenant Controls** – Partner repository tracks API keys, protocol entitlements, and TPS allocations. Reserve/release helpers illustrate how tenancy isolation and throttling can be enforced.
- **Firewall Engine** – Service-provider firewall with rule matching across tenant, source, destination, content keywords, and protocol. Designed for hot reloading and future expansion (geo, regex, ML scoring, etc.).
- **Service Delivery Platform (SDP)** – `internal/sdp` sketches a service registry so partners can register downstream services (HTTP callbacks, SMPP binds, USSD menus).
- **Service Creation Environment (SCE)** – `internal/sce` provides a workflow scaffold for drag-and-drop logic. Blueprints demonstrate how to execute workflows in-line with message processing.
- **Observability** – Lightweight `/metrics` endpoint with text counters and latency averages that can be scraped by Prometheus, VictoriaMetrics, or proprietary collectors.
- **Application Wiring** – `internal/app` orchestrates startup/shutdown, manages lifecycle for all concurrent services, and emits structured logs.

## Scalability Considerations

- The pipeline worker pool defaults to 4096 goroutines and a 500k message buffer. This can be tuned alongside autoscaling policies.
- Horizontal scale is achieved by running multiple instances behind protocol-aware load balancers, with Redis/Postgres providing shared state.
- SIGTRAN and SMPP stubs emit heartbeat logs; production deployments would replace these stubs with full protocol stacks such as `go-sigtran` and `go-smpp`.

## Extending the Blueprint

1. **Protocol Stacks** – Integrate mature SMPP/SIGTRAN libraries, implement session management, and route MO/MT flows via the pipeline engine.
2. **Persistence** – Swap in Postgres/Redis repositories with connection pooling and optimistic throttling counters.
3. **Firewall Console** – Build a React/Next.js frontend consuming REST management APIs to manage firewall rules, partner onboarding, and analytics.
4. **Workflow Runtime** – Persist SCE workflows, execute decision trees, and emit events to the SDP registry for partner hooks.
5. **Delivery Subsystems** – Add asynchronous delivery workers for outbound traffic, DLR handling, retry policies, and load-balanced gateway selection.

## SDP Integration Strategy

- Expose REST and gRPC interfaces from the SDP module for partners to register services, subscribe to events, and push/receive content.
- Use the SCE to author partner-specific workflows that call into the SDP for application logic (billing, content gating, MO routing).
- Implement tenant-specific sandboxes within the SDP to isolate partner resources, combined with per-tenant metrics for billing/reporting.

## Firewall Integration Guidance

- Deploy firewall policies via management APIs and store them in a replicated data store (e.g. PostgreSQL with LISTEN/NOTIFY or etcd).
- Extend `MatchCriteria` to support regex, prefix, geo-IP, time windows, content scoring, and anomaly detectors.
- Provide realtime dashboards (React frontend) for operators to monitor rule hits, quarantined traffic, and drill into tenant activity.

This blueprint accelerates the migration to a Go-based SMSC with concurrency, tenancy, and firewall scaffolding already in place, enabling focused investment on protocol depth and operational tooling.
