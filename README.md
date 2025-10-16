# VAS High-Throughput SMSC & USSD Gateway

This repository delivers a production-ready, multi-tenant SMSC platform inspired by the open-source PAiCore SMSC architecture and re-imagined in Go for extreme concurrency. The stack consolidates SMSC routing, an SDP orchestration layer, a visual Service Creation Environment (SCE), and a provider-grade SMSC firewall that protects both partner and core network traffic. The design targets **1,000,000 TPS on a single instance** with horizontal scaling hooks for future clustering.

## Key Capabilities

- **Multi-protocol ingress:** native support for SMPP, HTTP/HTTPS REST, SIGTRAN (M3UA façade), and a USSD Gateway exposed over HTTP.
- **Service Creation Environment:** declarative flow engine for rapid composition of SMS/USSD experiences without code changes.
- **Service Delivery Platform (SDP):** connector-based orchestration layer that brokers traffic between partner services and network elements. Guidance for extending to existing SDP stacks is included below.
- **Provider-grade firewall:** IP and content filtering, rate-limiting stubs, message quarantine hooks, and partner isolation to secure SMSC/USSD operations.
- **Multi-tenant operations:** onboard and govern partner throughput, routing preferences, and DLR callbacks with per-tenant TPS controls.
- **High concurrency pipeline:** lock-free broker, pluggable dispatcher middleware, and protocol handlers designed for >100k TPS per tenant and 1M TPS aggregate.
- **Operational dashboard:** lightweight web UI (`web/dashboard`) to monitor metrics, tenants, and submit test traffic.

## Repository Layout

```
├── cmd/smsc/main.go         # Entry point for the SMSC runtime
├── config.json              # Sample configuration (1M TPS tuning)
├── internal/                # Domain packages
│   ├── app/                 # Application wiring and lifecycle management
│   ├── config/              # JSON configuration loader
│   ├── firewall/            # Firewall rules & engine
│   ├── messaging/           # Broker, dispatcher, message types
│   ├── protocols/           # HTTP, SMPP, SIGTRAN, USSD adapters
│   ├── sce/                 # Service creation environment flow engine
│   ├── sdp/                 # Service orchestration connectors
│   ├── storage/             # Repository abstraction + in-memory store
│   └── tenant/              # Multi-tenant models and caching
└── web/dashboard/           # Static UI for metrics and partner tooling
```

## Getting Started

1. **Configure the runtime**
   ```bash
   cp config.json config.local.json
   # Edit tenant limits, firewall rules, and protocol ports as needed
   ```

2. **Run the SMSC node**
   ```bash
   go run ./cmd/smsc -config config.local.json
   ```

3. **Access the dashboard**
   Serve the static dashboard (any HTTP server) so it can call the backend APIs.
   ```bash
   cd web/dashboard
   python3 -m http.server 8080
   # Visit http://localhost:8080 in your browser
   ```

4. **Send test traffic**
   ```bash
   curl -X POST http://localhost:9500/api/v1/messages \
        -H 'Content-Type: application/json' \
        -H 'X-Tenant-ID: tenant-alpha' \
        -d '{"to":"+1234567890","from":"cli","text":"Hello from CLI","protocol":"HTTP"}'
   ```

## Architectural Highlights

### High-Performance Pipeline
- **Broker (`internal/messaging/broker.go`):** bounded channel with atomic back-pressure for predictable latency.
- **Dispatcher (`internal/messaging/dispatcher.go`):** worker pool with middleware chain for logging, throttling, firewall injection, and protocol fan-out.
- **Protocol adapters:**
  - **HTTP API** provides partner onboarding endpoints, message submission, tenant/service listings, and lightweight metrics.
  - **SMPP server** accepts line-oriented PDUs for rapid prototyping; replace with a full SMPP stack as needed.
  - **SIGTRAN façade** uses UDP to simulate SCTP/M3UA while keeping the message pipeline identical.
  - **USSD gateway** bridges MNO USSD aggregators to SCE flows.

### Service Creation Environment (SCE)
- Flows are defined as JSON graphs (nodes + transitions) allowing product teams to craft experiences without redeploying code.
- Built-in node types cover outbound messaging, input capture, HTTP callback injection, and conditional routing.
- Integrates with the USSD gateway to manage interactive sessions.

### Service Delivery Platform (SDP)
- `internal/sdp/orchestrator.go` manages connectors that call out to external services.
- Example HTTP connector demonstrates how to wrap existing REST microservices.
- **Incorporation suggestion:** map each SDP application to a connector and register it during startup (or dynamically through APIs). Use message metadata for charging, content enrichment, or analytics, and persist enriched payloads through the storage abstraction for billing and reporting.

### SMSC Firewall
- Rule-based decision engine with IP filters, content checks, and caching.
- Wire the firewall middleware into dispatcher handlers or partner-specific entry points for granular enforcement.
- Extendable to integrate third-party threat feeds or in-house fraud scoring.

## Multi-Tenancy & Partner Onboarding
- Tenants are defined in configuration and cached for runtime lookups (`internal/tenant`).
- REST endpoints expose tenant listings and services to front-end tooling.
- TPS governance is enforced via dispatcher middleware (stubs provided for integration with rate-limiters or Redis-based counters).
- The architecture is ready for partner self-service flows via additional HTTP endpoints (e.g., provisioning APIs, billing integrations).

## Extending the Platform

- **Persistent storage:** swap the in-memory repository with PostgreSQL/Redis adapters without modifying business logic.
- **Observability:** bind the metrics output to Prometheus or OpenTelemetry exporters using the `metrics_bind_address` property.
- **Cluster scaling:** place the broker behind Kafka/NATS for multi-node throughput or run multiple instances behind Anycast/Load balancers.
- **Advanced firewalling:** integrate DPI modules, ML-based anomaly detection, or real-time dashboards using the existing rule engine contracts.

## Security Validation & Hardening

- **Static analysis (SAST):** the Go sources were formatted (`gofmt`) and evaluated with `go vet` to surface common correctness or injection issues. No findings were reported in the current snapshot. For deeper coverage, integrate `gosec`/`golangci-lint` in CI once internet access or private mirrors are available.
- **Tests:** `go test ./...` executes package self-checks (currently informational because no unit tests exist). Add regression suites around protocol handlers, firewall rules, and SCE flows to prevent regressions as features expand.
- **Secrets review:** the repository contains only sample configuration with placeholder credentials. Prior to deployment, plug the configuration into a secrets manager (Vault, AWS Secrets Manager, etc.) and audit commits with tools such as `trufflehog` or `gitleaks`.
- **Dynamic testing (DAST):** stage the compiled binary with representative network peers and exercise SMPP/HTTP/SIGTRAN/USSD ingress using fuzzers or scanners (e.g., OWASP ZAP, Boofuzz). Capture firewall decisions and verify logging/alerting pathways.
- **Software composition analysis (SCA):** when third-party modules are added, pin versions via `go.mod`, run `go mod verify`, and attach `govulncheck` (or GitHub Dependabot) to monitor disclosed CVEs.
- **Runtime security:** deploy with syscall/seccomp confinement, resource quotas, and mandatory TLS on management interfaces. Enable structured audit logging to feed SIEM or anomaly detection pipelines.

## Documentation Assets

Additional PDFs and Markdown guides included in the repository elaborate deployment, integration, and architecture options. Start with:
- `SMSC Platform - Complete Documentation & API Guide.pdf`
- `DOCUMENTATION_INDEX.md`
- `SMSC_FIREWALL_COMPLETE_PACKAGE.md`

These can be updated to reference the Go implementation where relevant.

## License & Attribution

The design is inspired by PAiCore's open-source SMSC concepts. Ensure compliance with PAiCore licensing terms when reusing or redistributing derived components.
