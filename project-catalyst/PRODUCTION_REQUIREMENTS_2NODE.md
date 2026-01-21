# Production Requirements (Strict 2-Node Active-Standby)

**Version:** 3.0.0 (Strict Twin-Server)
**Date:** 2026-01-19
**Scope:** Two Physical Servers Only (No Witness Node)

> **⚠️ ARCHITECTURAL WARNING:**
> With exactly 2 nodes, **Automatic Failover is unsafe** (Split-Brain risk).
> This topology uses **Asynchronous Replication** with **Manual Promotion** for disaster recovery.

---

## 1. Core Infrastructure (Compute)

### Physical Hardware (2 Servers Total)
*   **Server A (Primary):** Hosting All Active Masters.
*   **Server B (Standby):** Hosting All Replicas/Standbys.
*   **Resources:** 32+ Cores, 128GB+ RAM, NVMe RAID 1.
*   **Interconnect:** Dual 10Gbps Direct Link (Backhaul) for replication.

---

## 2. Persistent Storage (Databases)

All clusters are configured as **Primary + Replica** (1+1).

### A. Document Store (SDP Core)
*   **Technology:** MongoDB v6.0+
*   **Topology:** 2 Nodes (1 Primary, 1 Secondary).
*   **Config:** `priority=1` (Node A), `priority=0` (Node B).
*   **Failover:** **Manual.** If A dies, admin runs `rs.stepDown()` or forces election on B.

### B. Relational Store (OCS Charging)
*   **Technology:** PostgreSQL v15+ (Standard) - *Yugabyte dropped due to 3-node requirement.*
*   **Topology:** 2 Nodes (Primary-Standby).
*   **Config:** Streaming Replication (Async).
*   **Failover:** **Manual.** Promote Standby to Primary via touch-file or command.

### C. Event Bus (Redpanda)
*   **Technology:** Redpanda
*   **Topology:** 1 Node (Single Broker on Node A).
    *   *Alternative:* 3 Brokers (Running 2 on Node A, 1 on Node B) -> **NOT RECOMMENDED** (If A dies, cluster dies).
    *   *Decision:* Run Single Broker on Node A. Back it up to Node B via file-level sync or Sequential Broker (Active-Passive).

### D. In-Memory (SMPP State)
*   **Technology:** Redis (Standard)
*   **Topology:** Master-Replica.
*   **Failover:** **Manual.** Update `sdp-core` config to point to Node B IP if A dies.

---

## 3. Network & Gateways

### Traffic Distribution
*   **Ingress VIP (Keepalived):** Floating IP.
    *   **Normal:** VIP resides on Node A.
    *   **Failure:** VIP moves to Node B (VRRP).
*   **Symmetry:**
    *   **Node A:** Handles 100% of Traffic.
    *   **Node B:** Handles 0% of Traffic (Cold Standby) OR Read-Only Analytics.

### Operational Benefit
*   **Simplicity:** No complex consensus algorithms fighting each other.
*   **Cost:** Minimal hardware spend.
*   **Consistency:** Zero chance of data divergence (Split Brain) because B never auto-promotes.

---

## 4. Disaster Recovery Procedure (The "Manual Switch")

**Scenario: Node A Meltdown (Fire/Power Loss)**

1.  **Switch Network:** Keepalived automatically moves VIP to Node B.
    *   *Impact:* Services visible, but returning "Db Connection Errors".
2.  **Promote Postgres:**
    *   SSH to Node B.
    *   `pg_ctl promote`
3.  **Promote Mongo:**
    *   SSH to Node B.
    *   `rs.initiate(...)` (Force re-config as Single node).
4.  **Start Redpanda:**
    *   Start Redpanda on Node B (Empty state or restored from backup).
5.  **Restart Apps:**
    *   Restart K8s Pods on Node B to connect to local databases.

**Estimated RTO (Recovery Time):** 15-30 Minutes.
**Estimated RPO (Data Loss):** <1 Second (Async Replication Lag).
