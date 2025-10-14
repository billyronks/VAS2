# Go-based SMSC & USSD Gateway Blueprint

This repository contains a GoLang blueprint for building a multitenant, high-throughput SMSC inspired by the PAiCore open-source implementation. The focus is on architectural scaffolding, concurrency patterns, and extensibility to reach 100,000 TPS per instance while supporting SMPP, SIGTRAN, HTTP/HTTPS, and USSD traffic.

> **Important:** This is not a production-ready SMSC. Protocol servers, persistence layers, and billing engines are represented by stubs so that teams can iterate quickly while layering on organisation-specific logic.

## Features Provided

- Concurrency-first processing pipeline with configurable worker pools and bounded queues.
- Shared message model for SMPP, SIGTRAN, HTTP/HTTPS, and USSD entry points.
- Multitenant partner repository with TPS reservation helpers and API key validation.
- Service-provider firewall skeleton supporting allow/deny/quarantine rules with extensible match criteria.
- Service Delivery Platform (SDP) registry and Service Creation Environment (SCE) workflow scaffolding.
- Lightweight metrics endpoint exposing counters and latency statistics for integration with Prometheus or other collectors.
- Graceful application bootstrap/shutdown wiring and structured logging.

## Getting Started

1. Install Go 1.22+
2. Clone the repository and initialise modules:
   ```bash
   go mod download
   ```
   (Requires internet access to fetch dependencies.)
3. Run the application entry point:
   ```bash
   go run ./cmd/smsc
   ```
4. Send a test HTTP message:
   ```bash
   curl -X POST http://localhost:9500/api/v1/messages \
     -H 'Content-Type: application/json' \
     -d '{"tenant_id":"demo","source":"23324","destination":"+155555501","payload":"Hello"}'
   ```

## Next Steps for Production

- Integrate production-grade SMPP/SIGTRAN stacks (e.g. `github.com/fiorix/go-smpp`, `github.com/wmnsk/go-sigtran`).
- Replace in-memory repositories with Postgres/Redis backed implementations for durability and distributed throttling.
- Build management and partner onboarding APIs plus an operator console (React/Next.js) for the firewall and SDP.
- Implement delivery pipelines, DLR handling, billing, and partner-specific workflows using the SCE module.
- Add horizontal scaling via Kubernetes or Nomad with protocol-aware load balancers and distributed tracing.

Refer to [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for a deep dive into component responsibilities and expansion paths.
