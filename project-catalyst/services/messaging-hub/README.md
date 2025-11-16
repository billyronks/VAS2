# Messaging Hub Service

A high-performance, multi-channel messaging service supporting WhatsApp, Telegram, Facebook Messenger, Viber, Google RCS, and custom XMPP.

## Features

- **Multi-Channel Support**:
  - WhatsApp Business API
  - Telegram Bot API
  - Facebook Messenger Platform
  - Viber Business Messages
  - Google RCS
  - Custom XMPP/Instant Messaging
  - High-performance SMPP Server (100K+ TPS)

- **Advanced Capabilities**:
  - AI-powered message routing
  - Real-time translation (100+ languages)
  - End-to-end encryption
  - Message analytics and insights
  - Chatbot framework with NLP
  - Blockchain-based audit trail

- **Performance**:
  - Target: 100,000+ TPS
  - Latency: <50ms p99
  - Redis caching layer
  - Connection pooling
  - Horizontal scaling

## Architecture

```
┌─────────────────┐
│   API Gateway   │
└────────┬────────┘
         │
    ┌────┴────┐
    │  Router │
    └────┬────┘
         │
    ┌────┴────────────────────────────────┐
    │                                      │
┌───┴────┐ ┌──────────┐ ┌──────────┐ ┌───┴────┐
│WhatsApp│ │ Telegram │ │Messenger │ │  SMPP  │
└────────┘ └──────────┘ └──────────┘ └────────┘
```

## Configuration

```env
# Service
SERVICE_NAME=messaging-hub
HTTP_PORT=8085
GRPC_PORT=9095
METRICS_PORT=9105

# Database
DATABASE_URL=postgresql://user:pass@localhost:5432/catalyst
REDIS_URL=redis://localhost:6379

# WhatsApp
WHATSAPP_API_URL=https://graph.facebook.com/v18.0
WHATSAPP_ACCESS_TOKEN=your_token
WHATSAPP_PHONE_NUMBER_ID=your_phone_number_id
WHATSAPP_VERIFY_TOKEN=your_verify_token

# Telegram
TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_WEBHOOK_URL=https://your-domain.com/telegram/webhook

# Facebook Messenger
MESSENGER_PAGE_ACCESS_TOKEN=your_page_token
MESSENGER_VERIFY_TOKEN=your_verify_token
MESSENGER_APP_SECRET=your_app_secret

# Viber
VIBER_AUTH_TOKEN=your_auth_token
VIBER_WEBHOOK_URL=https://your-domain.com/viber/webhook

# Translation
TRANSLATION_API_KEY=your_key
TRANSLATION_PROVIDER=google|deepl|azure

# AI/ML
AI_MODEL_ENDPOINT=http://ml-service:8000
AI_ROUTING_ENABLED=true

# Blockchain
BLOCKCHAIN_ENABLED=true
BLOCKCHAIN_NETWORK=ethereum|polygon
BLOCKCHAIN_RPC_URL=your_rpc_url
```

## API Endpoints

### REST API

```bash
# Send message
POST /api/v1/messages
{
  "channel": "whatsapp|telegram|messenger",
  "to": "+1234567890",
  "content": {
    "type": "text|image|video|file",
    "text": "Hello World",
    "media_url": "https://..."
  },
  "options": {
    "translate": true,
    "language": "es",
    "ai_routing": true
  }
}

# Get message status
GET /api/v1/messages/{message_id}

# List messages
GET /api/v1/messages?channel=whatsapp&status=sent

# Analytics
GET /api/v1/analytics/summary
GET /api/v1/analytics/channel/{channel}
```

### gRPC API

```protobuf
service MessagingHub {
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);
  rpc GetMessage(GetMessageRequest) returns (Message);
  rpc StreamMessages(StreamMessagesRequest) returns (stream Message);
}
```

## Usage Examples

### Send WhatsApp Message

```bash
curl -X POST http://localhost:8085/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "whatsapp",
    "to": "+1234567890",
    "content": {
      "type": "text",
      "text": "Hello from Catalyst!"
    }
  }'
```

### Send with Translation

```bash
curl -X POST http://localhost:8085/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "telegram",
    "to": "user_id",
    "content": {
      "type": "text",
      "text": "Hello!"
    },
    "options": {
      "translate": true,
      "language": "es"
    }
  }'
```

## Development

```bash
# Build
make build SERVICE=messaging-hub

# Run locally
go run ./cmd

# Run tests
make test SERVICE=messaging-hub

# Run with Docker
docker-compose up messaging-hub
```

## Performance Tuning

### Redis Configuration

```go
cache.Config{
    PoolSize:         100,
    MinIdleConns:     10,
    ConnMaxIdleTime:  5 * time.Minute,
    DefaultTTL:       15 * time.Minute,
}
```

### Database Connection Pool

```go
pgxpool.Config{
    MinConns:          10,
    MaxConns:          100,
    MaxConnLifetime:   1 * time.Hour,
    MaxConnIdleTime:   15 * time.Minute,
}
```

## Monitoring

- Metrics: http://localhost:9105/metrics
- Health: http://localhost:8085/health
- Traces: Exported to Jaeger

## License

Proprietary - Project Catalyst
