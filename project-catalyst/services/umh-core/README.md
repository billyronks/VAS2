# Unified Messaging Hub (UMH)

The Unified Messaging Hub is the data-plane workhorse responsible for ingesting, routing, and monitoring omnichannel traffic across SMS, RCS, OTT, and custom IP messaging.

## Capabilities
- SMPP/HTTP ingress abstraction with policy-driven routing.
- Store-and-forward queue backed by Kafka topics and Postgres persistence.
- MNP/HLR lookup integrations and delivery receipt normalization.
- gRPC + REST APIs for provisioning routes and submitting messages.

## Configuration

| Variable | Description |
|----------|-------------|
| `UMH_SERVICE_NAME` | Logical service name |
| `UMH_HTTP_PORT` | REST ingress port |
| `UMH_GRPC_PORT` | gRPC port |
| `UMH_METRICS_PORT` | Prometheus metrics port |
| `UMH_KAFKA_BROKERS` | Kafka bootstrap servers |
| `UMH_JWT_SECRET` | HMAC secret for JWT validation |
| `UMH_JWT_ISSUER` | Expected issuer |
| `UMH_ALLOWED_AUDIENCES` | Allowed audiences for access tokens |
| `UMH_TLS_CERT` / `UMH_TLS_KEY` | Optional TLS assets |

## Usage

```bash
export UMH_SERVICE_NAME=catalyst-umh
export UMH_HTTP_PORT=8081
export UMH_GRPC_PORT=9091
export UMH_METRICS_PORT=9101
export UMH_KAFKA_BROKERS=localhost:9092
export UMH_JWT_SECRET=local-dev-secret
export UMH_JWT_ISSUER=local-idp
export UMH_ALLOWED_AUDIENCES=console,automation

go run .
```

Submit a message via REST:

```bash
curl -X POST https://localhost:8081/api/v1/messages \
  -H "Authorization: Bearer <token>" \
  -d '{"tenantId":"tenant-123","channel":"sms","destination":"+1555123456","payload":{"text":"Hello"}}'
```

List routes via gRPC:

```bash
grpcurl -d '{}' -insecure \
  -H "Authorization: Bearer <token>" \
  localhost:9091 vas.umh.v1.MessagingService/ListRoutes
```

## Docker

```bash
docker build -t catalyst-umh:dev .
```
