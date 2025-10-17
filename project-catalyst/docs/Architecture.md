# Project Catalyst Architecture

## 1. High-Level C4 Overview

```mermaid
C4Context
    title System Context Diagram - Project Catalyst
    Enterprise_Boundary(ec0, "Carrier Tenant") {
        Person(product_mgr, "Product Manager", "Configures new VAS offerings")
        Person(partner_dev, "Partner Developer", "Integrates third-party services")
        System_Ext(consumer_app, "End-user Channels", "Subscriber applications consuming VAS")
    }

    Enterprise_Boundary(ec1, "Project Catalyst Platform") {
        System(sdp, "Catalyst SDP Core", "Orchestrates services, partners, billing, policies")
        System(umh, "Unified Messaging Hub", "Carrier-grade SMS/OTT/RCS routing")
        System(firewall, "Messaging Firewall", "Protects messaging flows with ML-driven detection")
        System(interactive, "Interactive Services Gateway", "USSD & IVR runtime with visual flow builder")
        System(compliance, "Compliance & Trust", "Audit, consent, and compliance automation")
        System(ui, "Catalyst Console", "Web experience for operators, developers, compliance officers")
    }

    Rel(product_mgr, ui, "Configures offerings, reviews analytics", "HTTPS")
    Rel(partner_dev, sdp, "Consumes APIs", "REST/gRPC over HTTPS/mTLS")
    Rel(consumer_app, umh, "Consumes messaging services", "SMS/OTT/RCS/USSD")
    Rel(sdp, umh, "Provisions routes & fetches delivery metrics", "Kafka, REST, gRPC")
    Rel(sdp, firewall, "Streams traffic telemetry", "Kafka, gRPC")
    Rel(umh, firewall, "In-line traffic inspection", "SIGTRAN, Kafka")
    Rel(umh, interactive, "Fallback orchestration & voice triggers", "gRPC")
    Rel(sdp, compliance, "Audit events & policy updates", "Kafka, REST")
    Rel(ui, sdp, "Control plane operations", "REST/gRPC")
```

## 2. Container Diagram

```mermaid
C4Container
    title Container Diagram - Project Catalyst
    System_Boundary(pc, "Project Catalyst") {
        Container_Boundary(core, "Core Services") {
            Container(sdp_api, "SDP API", "Go", "REST/gRPC API for orchestration, partner management, billing")
            Container(umh_ingress, "Messaging Ingress", "Go", "SMPP/HTTP ingestion, Kafka producers")
            Container(fw_runtime, "Firewall Runtime", "Go", "ML-driven rule engine, SS7 inspection")
            Container(interact_ctrl, "Interactive Control", "Go", "USSD/IVR orchestration, SIP and DIAMETER adapters")
            Container(compliance_ctrl, "Compliance Control", "Go", "Audit logging, consent APIs, policy enforcement")
        }

        Container_Boundary(data, "Data Plane") {
            ContainerDb(pg, "PostgreSQL", "Managed PostgreSQL", "Multi-tenant relational store")
            ContainerDb(kafka, "Kafka", "Strimzi/Confluent", "Messaging backbone")
            ContainerDb(otel, "OpenTelemetry Collector", "OTel", "Traces & metrics export")
            ContainerDb(ml, "ML Feature Store", "PostgreSQL + Redis", "Firewall anomaly detection features")
        }

        Container_Boundary(experience, "Experience Layer") {
            Container(ui_console, "Catalyst Console", "React/TypeScript", "Operator dashboard and developer portal")
            Container(flow_builder, "Visual Flow Builder", "React/TypeScript", "No-code composer for USSD & IVR flows")
        }

        Container_Boundary(security, "Security & Access") {
            Container(api_gateway, "API Gateway", "Envoy + OPA", "mTLS termination, rate limiting, authZ")
            Container(vault, "Secrets Vault", "HashiCorp Vault", "Secret management and certificate issuance")
        }
    }

    Rel(sdp_api, kafka, "Publishes orchestration events")
    Rel(umh_ingress, kafka, "Produces message events & consumes routing rules")
    Rel(fw_runtime, kafka, "Consumes traffic telemetry, publishes alerts")
    Rel(interact_ctrl, kafka, "Consumes flow triggers, publishes session events")
    Rel(sdp_api, pg, "Stores partner/billing data")
    Rel(compliance_ctrl, pg, "Stores audit logs & compliance artifacts")
    Rel(fw_runtime, ml, "Updates feature store for models")
    Rel(api_gateway, sdp_api, "Routes authenticated requests")
    Rel(ui_console, sdp_api, "Control plane APIs")
    Rel(flow_builder, interact_ctrl, "Publishes flow definitions")
```

## 3. Component Diagram - Unified Messaging Hub

```mermaid
C4Component
    title Component Diagram - Unified Messaging Hub
    Container_Boundary(umh, "UMH Core") {
        Component(ingestor, "Protocol Ingestors", "Go", "SMPP, HTTP, REST webhook intake")
        Component(ss7_stack, "SS7/SIGTRAN Stack", "Go + C bindings", "MAP/CAP processing")
        Component(router, "Routing Engine", "Go", "Quality/cost-based routing, fallback policies")
        Component(mnp, "MNP/HLR Resolver", "Go", "Caches lookup results, provider failover")
        Component(store_forward, "Store & Forward", "Go", "Retry engine backed by Kafka + PostgreSQL")
        Component(delivery, "Delivery Observability", "Go", "DLR normalization, webhook fan-out")
    }

    Rel(ingestor, ss7_stack, "PDU handoff")
    Rel(ss7_stack, router, "Routing decisions")
    Rel(router, store_forward, "Queue for delivery")
    Rel(store_forward, delivery, "Emit delivery receipts")
    Rel(router, mnp, "Resolve number portability")
    Rel(store_forward, kafka, "Produce message events")
    Rel(delivery, sdp_api, "Expose analytics & DLRs", "gRPC")
```

## 4. Deployment Diagram

```mermaid
graph TD
    subgraph Region A
        subgraph Kubernetes Cluster A
            sdpA[SDP Core Deployment]
            umhA[UMH StatefulSet]
            fwA[Firewall Deployment]
            igA[Interactive Gateway Deployment]
            compA[Compliance Service Deployment]
            kafkaA[(Kafka Cluster A)]
            pgA[(PostgreSQL Cluster A)]
        end
    end

    subgraph Region B
        subgraph Kubernetes Cluster B
            sdpB[SDP Core Deployment]
            umhB[UMH StatefulSet]
            fwB[Firewall Deployment]
            igB[Interactive Gateway Deployment]
            compB[Compliance Service Deployment]
            kafkaB[(Kafka Cluster B)]
            pgB[(PostgreSQL Cluster B)]
        end
    end

    sdpA <--> sdpB
    umhA <--> umhB
    fwA <--> fwB
    igA <--> igB
    compA <--> compB
    kafkaA <--> kafkaB
    pgA <--> pgB

    classDef service fill:#1f77b4,stroke:#0d3c61,stroke-width:2px,color:#fff;
    classDef data fill:#f5a623,stroke:#8c5b18,stroke-width:2px,color:#111;
    class sdpA,umhA,fwA,igA,compA,sdpB,umhB,fwB,igB,compB service;
    class kafkaA,pgA,kafkaB,pgB data;
```

## 5. Cross-Cutting Concerns

### Observability
- OpenTelemetry SDK for traces and metrics.
- Central collector exports to Prometheus and Tempo.
- Log aggregation via Loki; JSON structured logs from every service.

### Security
- Mutual TLS enforced by Envoy gateway and SPIFFE/SPIRE identities.
- JWT tokens issued by identity provider; scopes validated by `pkg/auth` middleware.
- Row-level security (RLS) policies in PostgreSQL for multi-tenant data isolation.

### Data Management
- Primary data stored in PostgreSQL (Citus for horizontal scaling).
- Kafka topics for asynchronous events (`vas.orchestration`, `vas.messaging`, `vas.compliance`).
- Object storage (S3-compatible) for recordings and compliance artifacts.

### Resilience & Geo Redundancy
- Active-active clusters with conflict-free replicated data types (CRDT) for shared caches.
- Automated failover playbooks triggered via Platform Ops runbooks.
- Chaos engineering schedule integrated with CI/CD to validate recovery procedures.

### Developer Experience
- GitOps pipeline using ArgoCD to promote services across environments.
- Sandbox namespace with traffic isolation and synthetic data seeding.
- Developer portal surfaces API keys, usage analytics, and interactive API console.
