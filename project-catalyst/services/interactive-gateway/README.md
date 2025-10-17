# Interactive Services Gateway

The Interactive Services Gateway powers real-time USSD and IVR experiences while enabling non-technical teams to design journeys through the visual flow builder.

## Core Features
- Unified execution engine for USSD menus and IVR call flows.
- Session telemetry streamed to Kafka for analytics and policy enforcement.
- REST and gRPC APIs for flow management, publishing, and session inspection.
- Multi-tenant aware RBAC enforced via JWT scopes.

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `INTERACTIVE_SERVICE_NAME` | Logical service identifier |
| `INTERACTIVE_HTTP_PORT` | REST API port |
| `INTERACTIVE_GRPC_PORT` | gRPC port |
| `INTERACTIVE_METRICS_PORT` | Metrics endpoint |
| `INTERACTIVE_KAFKA_BROKERS` | Kafka brokers |
| `INTERACTIVE_JWT_SECRET` | JWT validation secret |
| `INTERACTIVE_JWT_ISSUER` | Expected issuer |
| `INTERACTIVE_ALLOWED_AUDIENCES` | Allowed audiences |
| `INTERACTIVE_TLS_CERT` / `INTERACTIVE_TLS_KEY` | Optional TLS assets |

## Run

```bash
export INTERACTIVE_SERVICE_NAME=catalyst-interactive
export INTERACTIVE_HTTP_PORT=8083
export INTERACTIVE_GRPC_PORT=9093
export INTERACTIVE_METRICS_PORT=9103
export INTERACTIVE_KAFKA_BROKERS=localhost:9092
export INTERACTIVE_JWT_SECRET=local-dev-secret
export INTERACTIVE_JWT_ISSUER=local-idp
export INTERACTIVE_ALLOWED_AUDIENCES=console,automation

go run .
```

## Docker

```bash
docker build -t catalyst-interactive:dev .
```
