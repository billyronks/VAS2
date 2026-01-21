# Production Requirements (Recommended 3-Node HA)

**Version:** 2.1.0 (High Availability Standard)
**Date:** 2026-01-19
**Scope:** Active-Active Deployment with Quorum

---

## 1. Core Infrastructure (Compute)

This architecture uses the **Twin-Tower + Witness Model** to ensure automatic failover and data safety.

### Physical Hardware
*   **Server A (Primary):** Hosting All Active Masters.
*   **Server B (Secondary):** Hosting All Standbys/Replicas.
*   **Witness Node:** (Virtual/VPS) 1 vCPU, 2GB RAM. **Required for Quorum.**

---

## 2. Persistent Storage (Databases)

### A. Document Store (SDP Core)
*   **Technology:** MongoDB v6.0+
*   **Topology:** P-S-A (Primary-Secondary-Arbiter).
*   **Failover:** Automatic (<10s).

### B. Relational Store (OCS Charging)
*   **Technology:** PostgreSQL v15+ (Patroni) OR YugabyteDB.
*   **Topology:**
    *   **Postgres:** Primary-Standby + Etcd on Witness.
    *   **Yugabyte:** 3 Tablet Servers (A, B, Witness).
*   **Failover:** Automatic.

### C. Event Bus (Redpanda)
*   **Technology:** Redpanda
*   **Topology:** 3 Nodes (Data on A/B, Voting on Witness).

---

## 3. Network & Gateways

*   **Ingress VIP (Keepalived):** Floats between A and B.
*   **Load Balancing:** Active-Active (HAProxy on both nodes).

---

## 4. Operational Benefits
*   **Zero Downtime:** Can patch Server A while B handles traffic.
*   **Data Safety:** Guaranteed by Quorum (2 out of 3 votes required).

