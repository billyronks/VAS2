# Alaris Labs Unified Communications Backend (Go)

The backend demonstrates how Alaris Labs combines its inVoice wholesale voice stack with a hyper-scale Messaging Solutions hub. It is intentionally stubbed but preserves the concurrency, multitenant, and flexibility concepts used to serve Tier-1 carriers such as Orange, China Telecom, and OTT partners like Viber.

## Feature Highlights

- **Unified Protocol Connectors**: HTTP/S ingestion with channel overrides, SMPP listeners, SIGTRAN keep-alives, XMPP presence streams, OTT/social webhooks (WhatsApp, Instagram, Telegram, Messenger, Viber, RCS), and voice CDR batch feeds.
- **100K TPS Pipeline**: Lock-free worker pool with firewall enforcement, tenant TPS controls, and Flex Profiler metadata for deployment/payment/service-tier intelligence.
- **UCaaS Delivery Adapters**: HTTP adapters model downstream integrations with campaign portals, OTT APIs, and voice billing endpoints.
- **Service Tooling**: Service Creation Environment templates and SDP workflows for omnichannel campaigns and voice reconciliation.
- **Acrobatic Flexibility Hooks**: Configuration includes deployment modes (SaaS/On-Prem), payment models (License/MRC/Installment), and service tiers so the runtime can shape SLAs and billing logic per tenant.

## Running

```bash
cd backend
GO111MODULE=on go run ./cmd/smsc
```

Environment variable `SMSC_CONFIG` can reference a JSON file that follows `backend/config.sample.json`. Defaults include listener placeholders for all omnichannel connectors and voice ingestion.

## Extending

- Replace protocol stubs with production integrations (MongooseIM XMPP, Meta/Twilio/Telegram/Viber APIs, wholesale voice switches).
- Back Flex Profiler with tenant-specific data stores to personalize the Alaris Campaign Portal and inVoice billing experience.
- Persist firewall rules, workflows, and partner definitions in PostgreSQL/Redis to power the 200+ customer deployments across 40+ countries.
- Attach observability stacks (Prometheus, OpenTelemetry) and AI-driven routing/scoring engines to exploit the metadata emitted by the pipeline.
