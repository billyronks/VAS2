# High-Throughput SMSC / USSD Gateway (Go)

This backend provides a modular foundation for a 100,000 TPS SMSC that supports SMPP, HTTP/HTTPS, SIGTRAN, and USSD channels. The design reimagines the PAiCore SMSC flow with Go-based concurrency, tenant-aware rate limiting, and an integrated firewall, service creation environment (SCE), and service delivery platform (SDP).

## Features

- **Protocol Connectors**: HTTP/HTTPS ingestion, SMPP listener skeleton, SIGTRAN hook, and USSD gateway heartbeat pipeline.
- **Concurrency Pipeline**: Lock-free queue with configurable worker pool to sustain 100k TPS in a single instance.
- **SMSC Firewall**: Rule-based policy engine with allow/block/flag actions, supporting content filters, tenant scoping, and protocol-specific rules.
- **Rate Limiting**: Token-bucket limiter per tenant for multitenant partner throttling.
- **Service Creation Environment**: Template-driven service instantiation and sandboxing for rapid partner onboarding.
- **SDP Orchestrator**: Workflow engine for downstream integrations (billing, charging, external services).
- **Observability Hooks**: TPS counter utility and placeholders for Prometheus/Jaeger integration.

## Running

```bash
cd backend
GO111MODULE=on go run ./cmd/smsc
```

Environment variable `SMSC_CONFIG` can point to a JSON configuration file matching `internal/config.Config`. Without it, sane defaults for local development are used.

## Extending

- Implement SMPP and SIGTRAN connectors using production libraries in `internal/protocol`.
- Add delivery adapters for direct SMSC connections (SMPP, HTTP) or partner callbacks.
- Expand firewall rules storage (e.g., PostgreSQL) and expose APIs to manage them.
- Integrate Redis/Kafka for distributed queueing beyond single-instance 100k TPS.

