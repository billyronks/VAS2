# Project Catalyst: All-in-One Guide

This comprehensive guide consolidates the Product Requirements, Architecture, Configuration, Deployment, and API Reference for Project Catalyst.

---

# Part 1: Product Overview

## 1. Vision & Goals

Project Catalyst empowers communication service providers (CSPs), MVNOs, MNOs, and digital enterprises to design, launch, and scale value-added services with extreme agility. The platform must deliver:

- **Carrier-grade performance:** Sustain 100K+ TPS messaging throughput and 25K+ CPS voice workloads.
- **Omnichannel orchestration:** Unify SMS, OTT, RCS, USSD, IVR, and emerging channels.
- **Developer-first APIs:** Provide REST and gRPC contracts for every core capability, backed by sandbox environments.
- **Operational simplicity:** Opinionated defaults, self-healing automation, and progressive observability.
- **Security & compliance:** End-to-end encryption, RBAC, geo-fencing, and audit trails designed for ISO 27001 readiness.

## 2. Functional Requirements

### 2.1 Catalyst Service Delivery Platform (SDP)
- **Service Orchestration Engine**: Manage lifecycle of VAS applications; declarative workflow definitions.
- **API Gateway**: Unified ingress with JWT + mTLS auth; rate limiting.
- **Partner Management & Billing**: Multi-tenant onboarding; real-time charging pipeline.
- **Policy & Workflow Automation**: No-code builder; event-driven automation.
- **Unified Analytics Layer**: Aggregated dashboards.

### 2.2 Unified Messaging Hub (UMH)
- **Protocol Support**: SMPP 3.4, SS7/SIGTRAN, MAP/CAP, HTTP/REST, Webhooks.
- **Routing**: Quality, cost, and geo-based routing policies.
- **Store-and-Forward**: Persistent message queues (Kafka + DBaaS) with retry & DLQ.

### 2.3 Messaging Firewall
- **Threat Detection**: Signature-based SS7 inspection, ML-driven anomaly detection.
- **Policy Engine**: Rule sets for blocking/flagging.

### 2.4 Interactive Services Gateway
- **USSD & IVR Engines**: Session orchestration, menu templating.
- **Visual Flow Builder**: Drag-and-drop nodes.

### 2.5 Compliance & Trust Module
- **Regulation Templates**: GDPR, TRAI, TCPA frameworks.
- **Audit Service**: Immutable audit log.

---

# Part 2: Architecture

## 1. High-Level Overview

Project Catalyst is a microservices-based platform designed for high scalability and multi-tenancy. It leverages a modern tech stack including Go, MongoDB, DragonflyDB (Redis compatible), and YugabyteDB.

### Core Services
- **SDP Core**: Service Delivery Platform core, handling tenant management and workflows.
- **UMH Core**: Unified Messaging Hub core, managing message routing and policies.
- **OCS**: Online Charging System, handling balances, rating, and sessions.
- **Messaging Hub**: Interface for external messaging channels (e.g., WhatsApp).
- **Compliance Service**: Manages audit logs and compliance templates.

### Data Layer (DBaaS)
The platform uses a Database-as-a-Service (DBaaS) approach:
- **MongoDB**: Used for document storage (Tenants, Workflows, Routes, Messages, Audit Logs).
- **DragonflyDB**: Used for high-performance caching and session management.
- **YugabyteDB**: Used for transactional data (Balances, Accounts).

## 2. Container Diagram

```mermaid
C4Container
    title Container Diagram - Project Catalyst
    System_Boundary(pc, "Project Catalyst") {
        Container_Boundary(core, "Core Services") {
            Container(sdp_api, "SDP API", "Go", "REST/gRPC API")
            Container(umh_ingress, "Messaging Ingress", "Go", "SMPP/HTTP ingestion")
            Container(fw_runtime, "Firewall Runtime", "Go", "ML-driven rule engine")
            Container(interact_ctrl, "Interactive Control", "Go", "USSD/IVR orchestration")
            Container(compliance_ctrl, "Compliance Control", "Go", "Audit logging")
        }

        Container_Boundary(data, "Data Plane") {
            ContainerDb(mongo, "MongoDB (DBaaS)", "Managed MongoDB", "Document store")
            ContainerDb(yugabyte, "YugabyteDB (DBaaS)", "Managed Yugabyte", "Transactional store")
            ContainerDb(dragonfly, "DragonflyDB (DBaaS)", "Managed Redis", "Cache & Sessions")
            ContainerDb(kafka, "Kafka", "Strimzi/Confluent", "Messaging backbone")
        }
    }
```

---

# Part 3: Configuration & Deployment

## 1. Configuration

Services are configured via environment variables.

### Common Variables
- `LOG_LEVEL`: Logging level (debug, info, warn, error).
- `REGION`: Deployment region.

### DBaaS Configuration
- **MongoDB**:
  - `DBAAS_MONGODB_URI`: Connection string for MongoDB.
- **DragonflyDB**:
  - `DBAAS_DRAGONFLY_ADDR`: Address for DragonflyDB (e.g., `dragonfly:6379`).
  - `DBAAS_REDIS_ADDRS`: Comma-separated addresses (legacy support).
- **YugabyteDB**:
  - `DBAAS_YUGABYTE_HOST`: Hostname.
  - `DBAAS_YUGABYTE_USER`: Username.
  - `DBAAS_YUGABYTE_PASSWORD`: Password.
  - `DBAAS_YUGABYTE_DB`: Database name.

## 2. Deployment

The platform is containerized using Docker.

### Building
```bash
make build
```

### Running with Docker Compose
To run the entire platform locally, including mock DBaaS services:

1. **Prerequisites**: Ensure Docker and Docker Compose are installed.
2. **Run**:
   ```bash
   docker-compose up -d
   ```
3. **Verify**:
   - Check status: `docker-compose ps`
   - Access Console (if UI enabled): `http://localhost:3000`
   - API Gateways:
     - SDP Core: `http://localhost:8080`
     - UMH Core: `http://localhost:8081`

### Manual Installation
If you prefer running services individually:
1. **Build**: `make build`
2. **Set Environment Variables**: Refer to Configuration section.
3. **Run**: `./bin/sdp-core`, `./bin/umh-core`, etc.

---

# Part 4: API Reference

All APIs require mTLS and JWT bearer tokens issued by the Catalyst Identity Provider (IdP).

## 1. Catalyst SDP Core

### List Tenants
`GET /tenants`
- **Summary**: List tenants
- **Response**: `200 OK` (Array of Tenants)

### Create Tenant
`POST /tenants`
- **Summary**: Create tenant
- **Body**: `TenantCreateRequest`
- **Response**: `201 Created`

## 2. Unified Messaging Hub

### List Routes
`GET /routes`
- **Summary**: List routing policies
- **Response**: `200 OK`

### Submit Message
`POST /messages`
- **Summary**: Submit message for delivery
- **Body**: `MessageSubmitRequest`
- **Response**: `202 Accepted`

## 3. OCS (Online Charging System)

### Top Up Balance
`POST /api/v1/ocs/balance/topup`
- **Summary**: Top up subscriber balance
- **Body**: `TopUpRequest`

### Get Balance
`GET /api/v1/ocs/balance/:subscriberId`
- **Summary**: Get subscriber balance

## 4. Compliance Service

### Search Audits
`GET /audits`
- **Summary**: Search audit records
- **Params**: `tenantId`, `actor`
- **Response**: `200 OK`

### List Templates
`GET /compliance-templates`
- **Summary**: List compliance templates
- **Response**: `200 OK`

---

*Generated by Antigravity*
