# Catalyst SDP Core

The Catalyst Service Delivery Platform (SDP) orchestrates lifecycle management for all VAS services, partner onboarding, billing, and policy automation.

## Features
- REST and gRPC APIs for tenant onboarding, workflow deployment, and contract management.
- Kafka-backed event emission for orchestration and billing pipelines.
- JWT + mTLS authentication middleware with role-based scopes.
- Prometheus metrics endpoint and structured logging.

## Configuration

Environment variables use the `SDP_` prefix:

| Variable | Description | Default |
|----------|-------------|---------|
| `SDP_SERVICE_NAME` | Logical service name | `sdp-service` |
| `SDP_HTTP_PORT` | REST port | `8080` |
| `SDP_GRPC_PORT` | gRPC port | `9090` |
| `SDP_METRICS_PORT` | Prometheus metrics port | `9100` |
| `SDP_KAFKA_BROKERS` | Comma-separated Kafka brokers | _required for eventing_ |
| `SDP_POSTGRES_URL` | PostgreSQL connection string | _optional_ |
| `SDP_JWT_SECRET` | Shared secret for JWT validation | _required for auth_ |
| `SDP_JWT_ISSUER` | Expected JWT issuer | _required_ |
| `SDP_ALLOWED_AUDIENCES` | Comma-separated allowed audiences | _required_ |
| `SDP_TLS_CERT`/`SDP_TLS_KEY` | Paths to TLS certificate/key | _optional_ |

## Running Locally

```bash
export SDP_SERVICE_NAME=catalyst-sdp
export SDP_HTTP_PORT=8080
export SDP_GRPC_PORT=9090
export SDP_METRICS_PORT=9100
export SDP_KAFKA_BROKERS=localhost:9092
export SDP_JWT_SECRET=local-dev-secret
export SDP_JWT_ISSUER=local-idp
export SDP_ALLOWED_AUDIENCES=console,automation

go run .
```

### REST Examples

```bash
curl -X POST https://localhost:8080/api/v1/tenants \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Acme Mobile","region":"EU","sandboxEnabled":true}'
```

### gRPC Example

```bash
grpcurl -d '{}' -H "Authorization: Bearer <token>" \
  -insecure localhost:9090 vas.sdp.v1.OrchestrationService/ListTenants
```

## Docker

```bash
go build -o bin/sdp
./bin/sdp
```

Or use the provided Dockerfile:

```bash
docker build -t catalyst-sdp:dev .
```
