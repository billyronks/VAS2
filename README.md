# Alaris Labs UCaaS Enablement Blueprint

This repository captures a Go-powered reference implementation of the Alaris Labs unified communications stack. It demonstrates how the inVoice wholesale voice suite and omnichannel Messaging Solutions share a common, ultra-high-throughput core capable of 100,000 TPS for messaging while processing more than 10 billion CDRs every month. The blueprint highlights how the platform's "Acrobatic Flexibility" business model is wired into the codebase so teams can ship SaaS or on-prem deployments, price via license/MRC/installments, and mix service tiers without re-engineering the runtime.

> **Note:** All protocol integrations are intentionally lightweight stubs. They illustrate concurrency, metadata propagation, and multi-tenant controls so product teams can plug in production-grade engines such as MongooseIM for XMPP, commercial OTT connectors, or existing billing switches.

## Capabilities Spotlight

- **Omnichannel Messaging Core** – Unified ingestion pipeline for SMPP, HTTPS, XMPP, and OTT/social webhooks (WhatsApp, Instagram, Telegram, Messenger, Viber, RCS). Extensible HTTP API supports channel-aware submissions and omnichannel fallback metadata.
- **inVoice-Grade Voice Processing** – SIGTRAN keep-alives and voice CDR batching demonstrate hooks for 25,000 CPS routing and 10B+ monthly CDR reconciliation.
- **Acrobatic Flexibility Engine** – Deployment, payment, and service-tier options are propagated through every message so downstream workflows can adjust governance, SLAs, or commercial models per tenant.
- **Carrier-Class Security & Governance** – Policy firewall, tenant-aware rate limiting, RBAC-friendly metadata, and workflow orchestration stubs show how Orange, China Telecom, or Viber-scale operators stay compliant.
- **UCaaS Enablement APIs** – Service Creation Environment and Service Delivery Platform scaffolds allow customers to craft white-label campaign portals, omnichannel flows, and partner integrations without touching core code.

## Getting Started

1. Install Go 1.22+.
2. Fetch dependencies:
   ```bash
   cd backend
   go mod download
   ```
3. Launch the reference stack:
   ```bash
   go run ./cmd/smsc
   ```
4. Submit an omnichannel message via HTTP (set `channel` to map to OTT/XMPP transports):
   ```bash
   curl -X POST http://localhost:9500/mo \
     -H 'Content-Type: application/json' \
     -d '{
       "id":"demo-1",
       "tenant_id":"orange",
       "source":"CampaignPortal",
       "destination":"+33123456789",
       "text":"Bonjour from the unified hub",
       "channel":"whatsapp"
     }'
   ```

The dispatcher enriches the submission with Acrobatic Flexibility metadata, runs firewall and rate-limiting, and forwards the payload to the configured omnichannel adapter for final delivery.

## Production Hardening Roadmap

- Swap protocol stubs with carrier-grade stacks (e.g., MongooseIM XMPP clusters, Meta/Facebook/Telegram Business APIs, SIGTRAN, advanced SMPP gateways).
- Integrate persistent storage (PostgreSQL, Redis, Kafka) for geo-redundant queuing, billing, rate plans, and historical analytics across 40+ countries.
- Extend the Service Creation Environment with a drag-and-drop campaign builder backing the white-label Alaris Campaign Portal.
- Implement analytics dashboards and AI-assisted routing for 100,000 TPS messaging firewalls and 5,000 msg/s per-node SMS firewall performance envelopes.
- Connect the blueprint to the deployment artifacts in `DEPLOYMENT.md` for SaaS vs. on-prem blueprints, RBAC policies, and observability packs.

For deeper technical context refer to [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) and the supporting deployment/integration guides in this repository.
