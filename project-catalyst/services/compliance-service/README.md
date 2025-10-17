# Compliance & Trust Service

The Compliance & Trust service centralizes regulatory reporting, consent management, and immutable audit trails to keep the Catalyst platform aligned with regional mandates.

## Capabilities
- Immutable audit log with tamper-evident retention.
- Compliance template catalog with jurisdiction-specific controls.
- REST and gRPC APIs for audit ingestion and retrieval.
- Kafka-based streaming to external SIEM and GRC systems.

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `COMPLIANCE_SERVICE_NAME` | Logical service identifier |
| `COMPLIANCE_HTTP_PORT` | REST port |
| `COMPLIANCE_GRPC_PORT` | gRPC port |
| `COMPLIANCE_METRICS_PORT` | Metrics endpoint |
| `COMPLIANCE_KAFKA_BROKERS` | Kafka brokers |
| `COMPLIANCE_JWT_SECRET` | JWT validation secret |
| `COMPLIANCE_JWT_ISSUER` | Expected issuer |
| `COMPLIANCE_ALLOWED_AUDIENCES` | Allowed audiences |
| `COMPLIANCE_TLS_CERT` / `COMPLIANCE_TLS_KEY` | Optional TLS assets |

## Run

```bash
export COMPLIANCE_SERVICE_NAME=catalyst-compliance
export COMPLIANCE_HTTP_PORT=8084
export COMPLIANCE_GRPC_PORT=9094
export COMPLIANCE_METRICS_PORT=9104
export COMPLIANCE_KAFKA_BROKERS=localhost:9092
export COMPLIANCE_JWT_SECRET=local-dev-secret
export COMPLIANCE_JWT_ISSUER=local-idp
export COMPLIANCE_ALLOWED_AUDIENCES=console,automation

go run .
```

## Docker

```bash
docker build -t catalyst-compliance:dev .
```
