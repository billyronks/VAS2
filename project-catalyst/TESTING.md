# Testing Guide - Project Catalyst

## Quick Start

### Test Messaging Services

Run the automated test suite to verify messaging infrastructure:

```powershell
.\test-messaging.ps1
```

This will test:
- Service health endpoints
- SMS message submission via UMH
- Multi-channel messaging (WhatsApp, Telegram)
- Translation features
- Firewall security checks
- Error handling

## Manual Testing

### 1. Test SMS via REST API

```bash
curl -X POST http://102.217.214.64:8091/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "test-tenant",
    "channel": "sms",
    "destination": "+1234567890",
    "payload": {
      "text": "Hello from Catalyst"
    }
  }'
```

### 2. Test WhatsApp Messaging

```bash
curl -X POST http://102.217.214.64:8095/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "whatsapp",
    "to": "1234567890",
    "content": {
      "type": "text",
      "text": "Hello from Catalyst"
    }
  }'
```

### 3. Test Firewall Service

```bash
curl -X POST http://102.217.214.64:8093/api/v1/check \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg-123",
    "sender": "1234567890",
    "content": "Test message"
  }'
```

## SMPP Testing with External Tools

### Using Melrose Labs SMSC Simulator

1. Sign up at https://melroselabs.com/services/smsc-simulator/
2. Get your SMPP credentials
3. Configure UMH to connect to the simulator
4. Send test messages and verify delivery receipts

### Using Auron SMPP Simulator (Windows)

1. Download from https://www.auronsoftware.com/
2. Configure bind parameters:
   - Host: Your SMSC/Simulator IP
   - Port: 2775 (default SMPP port)
   - System ID: Your credentials
   - Password: Your credentials
3. Test MT (Mobile Terminated) and MO (Mobile Originated) flows

## Load Testing

For performance testing (100K+ TPS target):

```bash
# Using Apache Bench
ab -n 10000 -c 100 -p message.json -T application/json \
  http://102.217.214.64:8091/api/v1/messages

# Using K6 (if installed)
cd tests/performance
k6 run --vus 100 --duration 5m load-test.js
```

## Service Endpoints (Remote Server)

| Service | Port | Health Check | Purpose |
|---------|------|--------------|---------|
| UMH Core | 8091 | /health | Unified Messaging Hub (SMS/SMPP routing) |
| Messaging Hub | 8095 | /health | Multi-channel messaging (WhatsApp, Telegram, etc.) |
| Firewall Service | 8093 | /health | Message filtering and security |
| Dashboard UI | 3000 | / | Web interface |

## Viewing Logs

```bash
# All services
ssh solaro@102.217.214.64 "cd project-catalyst && docker compose logs -f"

# Specific service
ssh solaro@102.217.214.64 "cd project-catalyst && docker compose logs -f messaging-hub"
```

## E2E Tests

Run the full end-to-end test suite:

```bash
cd tests/e2e
go test -v -timeout 15m ./...
```

**Note:** Update test file ports to match the new configuration (8090→8090, 8091, etc.)

## Common Issues

### Connection Refused
- Verify service is running: `docker compose ps`
- Check port mappings match configuration
- Ensure firewall allows traffic on the required ports

### Authentication Errors
- Most endpoints may require JWT tokens
- Configure `Authorization: Bearer <token>` header
- For testing, you may need to disable auth or use test credentials

### Message Delivery Failures
- Check SMSC/simulator connectivity
- Verify routing policies are configured
- Review firewall rules (may be blocking messages)
