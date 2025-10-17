# Messaging Firewall Service

The messaging firewall safeguards the Unified Messaging Hub with SS7-aware inspection, ML-driven anomaly detection, and real-time policy enforcement.

## Highlights
- Dynamic policy engine with black/grey/whitelisting and regex filtering.
- AI-assisted threat detection with Kafka-driven feedback loops.
- REST and gRPC APIs for managing policies and querying incidents.
- Prometheus metrics and structured audit logs.

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `FIREWALL_SERVICE_NAME` | Logical service name |
| `FIREWALL_HTTP_PORT` | REST API port |
| `FIREWALL_GRPC_PORT` | gRPC port |
| `FIREWALL_METRICS_PORT` | Metrics endpoint |
| `FIREWALL_KAFKA_BROKERS` | Kafka bootstrap servers |
| `FIREWALL_JWT_SECRET` | JWT validation secret |
| `FIREWALL_JWT_ISSUER` | Expected issuer |
| `FIREWALL_ALLOWED_AUDIENCES` | Allowed audiences |
| `FIREWALL_TLS_CERT` / `FIREWALL_TLS_KEY` | Optional TLS assets |

## Running

```bash
export FIREWALL_SERVICE_NAME=catalyst-firewall
export FIREWALL_HTTP_PORT=8082
export FIREWALL_GRPC_PORT=9092
export FIREWALL_METRICS_PORT=9102
export FIREWALL_KAFKA_BROKERS=localhost:9092
export FIREWALL_JWT_SECRET=local-dev-secret
export FIREWALL_JWT_ISSUER=local-idp
export FIREWALL_ALLOWED_AUDIENCES=console,automation

go run .
```

## Docker

```bash
docker build -t catalyst-firewall:dev .
```
