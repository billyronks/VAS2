# Unified Communications & inVoice Architecture Overview

This repository packages a Go backend and React frontend that modernise the Alaris Labs platform: a UCaaS enablement hub fusing 100,000 TPS messaging with the inVoice wholesale voice suite (10B+ CDRs/month). The design reflects Alaris Labs' Acrobatic Flexibility ethos—deployment, payment, and service tiers can be tuned per tenant without rewriting the runtime.

## Core Components

| Layer | Description |
|-------|-------------|
| **Omnichannel Ingress** | Connectors for SMPP, HTTP/S, XMPP, and OTT/social channels (WhatsApp, Instagram, Telegram, Messenger, Viber, RCS) normalize traffic into a shared message model. |
| **Flex-Aware Pipeline** | Lock-free worker pool with firewall, tenant rate limiting, and Flex Profiler metadata enrichment. Sized for 100K TPS bursts with bounded queues. |
| **Voice Processing Mesh** | SIGTRAN heartbeat listener and voice CDR ingestion channel model the inVoice Billing/LCR/MNP stack that handles 25K CPS and 10B+ monthly CDRs. |
| **SMSC/UC Firewall** | Policy engine capable of blocking/flagging SMS, OTT, and XMPP traffic with content, geo, and margin-based filters. |
| **Service Creation Environment** | Template-driven onboarding for omnichannel campaigns and bespoke voice workflows. |
| **Service Delivery Platform** | Workflow orchestrator that executes omnichannel fallback, revenue assurance, and partner callbacks. |
| **Operator Portal** | React dashboard visualising throughput, firewall posture, voice KPIs, and flexibility modes for Tier-1 operators. |

## Multitenancy & Flexibility

- Tenant metadata flows through the rate limiter, firewall, and Flex Profiler to honour service tiers and commercial models.
- White-label partners can launch omnichannel campaigns or voice services via SCE templates without touching core code.
- OTT and XMPP connectors are ready to integrate with carrier-grade engines (MongooseIM, Meta/Telegram/Viber APIs) for true UCaaS experiences.

## Performance Strategies

1. **Pipeline Concurrency** – 512 workers (configurable) and batched handlers sustain the advertised 100K TPS per instance.
2. **Geo-Redundant Voice** – Voice connector stubs highlight active-active deployments with metadata prepared for revenue assurance.
3. **Observability Hooks** – Structured logging, placeholder metrics, and metadata for dashboards ensure real-time Tier-1 visibility.
4. **Data Layer Options** – Config scaffolds Redis/PostgreSQL/Kafka backing stores for shared throttles, billing, and analytics.

## SDP & Campaign Enablement

- Use the SDP orchestrator to model omnichannel fallback (e.g., WhatsApp→SMS) and connect to partner billing or CRM systems.
- Extend SCE templates with drag-and-drop builders for the Alaris Campaign Portal or partner portals.
- Feed Flex metadata into UI themes and rate-card logic to surface deployment/payment tiers to reseller hierarchies.

## Roadmap

1. Integrate production protocol stacks (MongooseIM, OTT APIs, carrier voice switches) and certify against Tier-1 SLAs.
2. Back the Flex Profiler with configuration services so each tenant advertises bespoke commercial terms.
3. Attach AI/ML scoring to the firewall for 5,000 msg/s per-node SMS Firewall performance.
4. Publish Kubernetes/Terraform artefacts that cover SaaS, on-prem, and hybrid deployment modes across 40+ countries.

This blueprint demonstrates how Alaris Labs' dual ecosystems—Messaging Solutions and inVoice—coexist in a single, flexible platform that enables customers to compete as UCaaS providers.
