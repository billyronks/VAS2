# Project Catalyst Roadmap

This document outlines the strategic roadmap for the Project Catalyst VAS Platform, moving from the current foundational state to a scalable, production-ready system.

## Phase 1: Foundation (Completed)
**Goal:** Establish the core microservices architecture and service synchronization.

- [x] **Core Architecture:** Deployed `sdp-core` (Management) and `interactive-gateway` (Runtime).
- [x] **Data Persistence:** Implemented MongoDB for Operators and Services.
- [x] **Synchronization:** Implemented Event-Driven Sync (Redpanda/Kafka) and Bootstrap resilience.
- [x] **Service Onboarding:** Created Dashboard UI for service provisioning.
- [x] **Basic Routing:** Implemented In-Memory Router for Visual Flows.

## Phase 2: Connectivity & Integration (Current Focus)
**Goal:** Enable diverse connectivity options and external integration capabilities.

- [ ] **Advanced Routing (Internal vs External):**
    - [x] Schema Update: Support `Type="remote"` and `TargetURL`.
    - [x] Router Update: Proxy Remote services directly.
    - [x] Router Update: Proxy Remote services directly.
    - [x] **Custom Payload Integration:** Support existing remote platform payload (In-Progress).
    - [ ] **Contract Standardization (Future):** Enforce standardized JSON contracts (refer to [REMOTE_SERVICE_CONTRACT.md](./REMOTE_SERVICE_CONTRACT.md)).
- [ ] **SMPP Connector:**
    - [ ] Implement a standalone SMPP Adapter to handle persistent Telco connections.
    - [ ] Convert SMPP PDUs to internal HTTP/Event ingress.
- [ ] **Live Testing Strategy:**
    - [ ] Integrate with **Africa's Talking Sandbox** for realistic USSD simulation.
    - [ ] Verify End-to-End flow with callbacks.

## Phase 3: Resilience & Scale (Planned)
**Goal:** Harden the system for high-throughput traffic (target: 60k TPS).

- [ ] **Rate Limiting:** Implement per-tenant and per-partner rate limits (Token Bucket).
- [ ] **Billing Engine:**
    - [ ] Integrate Request-to-Pay or Airtime Deduction APIs.
    - [ ] Implement ledger for balance tracking (based on reference `smsc_golang`).
- [ ] **Load Balancing:** Ensure stateless gateway instances can autoscale behind a load balancer.

## Phase 4: Productization (Future)
**Goal:** Provide full self-service capabilities to tenants.

- [ ] **Partner Portal:** Allow 3rd party providers to onboard and manage their own services.
- [ ] **Analytics Dashboard:** Real-time visibility into Traffic, Errors, and Revenue.
- [ ] **Visual Flow Builder:** Enhance the React-based builder with more node types (API Call, Logic, DB Lookup).

---
*Last Updated: 2026-01-13*
