# Active-Active High Availability Deployment Architecture
# 1+1 Setup on Two Physical Servers

**Version**: 1.0.0
**Date**: 2025-11-25
**Deployment Type**: Active-Active (1+1)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                    Load Balancer Layer (HAProxy)                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   HTTP/S     │  │     SMPP     │  │   SIGTRAN    │          │
│  │  VIP: .100   │  │  VIP: .101   │  │   VIP: .102  │          │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘          │
└─────────┼──────────────────┼──────────────────┼──────────────────┘
          │                  │                  │
    ┌─────┴─────┬───────────┴──────┬──────────┴─────┐
    │           │                  │                 │
┌───▼───────────▼───┐          ┌───▼────────────▼───┐
│  Physical Server 1 │          │ Physical Server 2  │
│  ┌──────────────┐ │          │ ┌──────────────┐  │
│  │  VM1 (Node1) │ │          │ │ VM2 (Node2)  │  │
│  │  ACTIVE      │ │          │ │  ACTIVE      │  │
│  │              │ │          │ │              │  │
│  │ • HTTP/S     │ │          │ │ • HTTP/S     │  │
│  │ • SMPP       │ │          │ │ • SMPP       │  │
│  │ • SIGTRAN    │ │          │ │ • SIGTRAN    │  │
│  │ • K8s Node   │ │          │ │ • K8s Node   │  │
│  └──────────────┘ │          │ └──────────────┘  │
│  ┌──────────────┐ │          │ ┌──────────────┐  │
│  │ Shared       │ │          │ │ Shared       │  │
│  │ Storage      │◄┼──────────┼─►│ Storage      │  │
│  │ (GlusterFS)  │ │          │ │ (GlusterFS)  │  │
│  └──────────────┘ │          │ └──────────────┘  │
│  ┌──────────────┐ │          │ ┌──────────────┐  │
│  │ PostgreSQL   │ │          │ │ PostgreSQL   │  │
│  │ Primary      │◄┼──Sync────┼─►│ Replica      │  │
│  └──────────────┘ │          │ └──────────────┘  │
│  ┌──────────────┐ │          │ ┌──────────────┐  │
│  │ Redis        │ │          │ │ Redis        │  │
│  │ Master       │◄┼──Sync────┼─►│ Slave        │  │
│  └──────────────┘ │          │ └──────────────┘  │
└────────────────────┘          └───────────────────┘
          │                              │
    ┌─────▼──────────────────────────────▼─────┐
    │      Network (Keepalived + VRRP)         │
    │      Heartbeat on dedicated interface     │
    └───────────────────────────────────────────┘
```

---

## Deployment Specifications

### 1. Physical Server Requirements

#### **Server 1 (Physical Host 1)**
```
Hostname: catalyst-phy-01
Location: Datacenter A / Rack 1
Role: Primary Kubernetes Master + Worker
```

#### **Server 2 (Physical Host 2)**
```
Hostname: catalyst-phy-02
Location: Datacenter A / Rack 2 (Different power feed)
Role: Secondary Kubernetes Master + Worker
```

### 2. Virtual Machine Specifications

#### **VM1 (Node 1) - On Physical Server 1**
```yaml
Hostname: catalyst-node-01
vCPUs: 32 cores
RAM: 128 GB
Disk 1 (OS): 500 GB SSD
Disk 2 (Data): 2 TB NVMe SSD
Disk 3 (Logs): 500 GB SSD
Network:
  - eth0: 192.168.100.11/24 (Management)
  - eth1: 192.168.101.11/24 (Data/Cluster)
  - eth2: 192.168.102.11/24 (Heartbeat - Dedicated)
  - eth3: 192.168.103.11/24 (Storage Network)
OS: Ubuntu 22.04 LTS Server
Hypervisor: KVM/QEMU
```

#### **VM2 (Node 2) - On Physical Server 2**
```yaml
Hostname: catalyst-node-02
vCPUs: 32 cores
RAM: 128 GB
Disk 1 (OS): 500 GB SSD
Disk 2 (Data): 2 TB NVMe SSD
Disk 3 (Logs): 500 GB SSD
Network:
  - eth0: 192.168.100.12/24 (Management)
  - eth1: 192.168.101.12/24 (Data/Cluster)
  - eth2: 192.168.102.12/24 (Heartbeat - Dedicated)
  - eth3: 192.168.103.12/24 (Storage Network)
OS: Ubuntu 22.04 LTS Server
Hypervisor: KVM/QEMU
```

---

## Hardware Requirements

### Physical Server Specifications (Each Server)

#### **CPU**
```
Processor: Intel Xeon Gold 6342 or AMD EPYC 7543
Cores: 32 cores / 64 threads minimum
Base Frequency: 2.8 GHz
Turbo: 3.5 GHz
Cache: 48 MB L3
TDP: 230W
Quantity: 2 CPUs per server (64 cores total)
```

#### **Memory**
```
Type: DDR4 ECC Registered
Speed: 3200 MHz
Capacity: 256 GB minimum per server
Configuration: 8x 32GB DIMMs
Recommended: 512 GB for production (16x 32GB)
```

#### **Storage**

**OS Disks**:
```
Type: NVMe SSD
Capacity: 1 TB per disk
RAID: RAID 1 (mirrored)
Quantity: 2x 1TB NVMe (per server)
Model: Samsung PM9A3 or Intel D7-P5520
```

**Data Disks**:
```
Type: NVMe SSD
Capacity: 4 TB per disk
RAID: RAID 10
Quantity: 4x 4TB NVMe (per server)
Model: Samsung PM9A3 3.84TB Enterprise
Total Usable: 8 TB per server (16 TB cluster-wide)
```

**Log Disks**:
```
Type: SSD SATA
Capacity: 1 TB per disk
RAID: RAID 1
Quantity: 2x 1TB SSD (per server)
```

#### **Network**

**Network Interface Cards (NICs)**:
```
Quantity: 4x 25GbE or 2x 100GbE per server
Type: Dual-port SFP28 or QSFP28
Model: Intel XXV710 or Mellanox ConnectX-6
Bonding: Active-Active LACP (802.3ad)

Interface Allocation:
  - eth0/eth1: 25GbE bonded (Management + Data)
  - eth2: 10GbE (Heartbeat - Dedicated, no bonding)
  - eth3/eth4: 25GbE bonded (Storage Network)
```

**Network Switches**:
```
Type: Layer 3 managed switches
Speed: 25GbE or 100GbE
Redundancy: 2 switches in stack configuration
Features: LACP, VLAN, QoS, VRRP
Model: Cisco Nexus 93180YC-FX or Arista 7050X3
```

#### **Power**

**Power Supplies**:
```
Type: Hot-swap redundant PSU
Capacity: 1600W Platinum (94% efficiency)
Quantity: 2 per server (N+1 redundancy)
Input: 200-240V AC
UPS: 10 kVA per server (30 min runtime minimum)
PDU: Dual PDU per server (different power feeds)
```

#### **RAID Controller**
```
Model: Broadcom MegaRAID 9560-16i or similar
Cache: 4GB with battery backup
Features: RAID 0, 1, 5, 6, 10, 50, 60
SAS/SATA/NVMe: Support all protocols
```

#### **Remote Management**
```
Type: IPMI 2.0 / Redfish
Features: Remote console, power control, sensor monitoring
Dedicated: 1GbE management port
```

---

## Total Hardware Bill of Materials (2 Servers)

| Component | Quantity | Unit Cost | Total Cost |
|-----------|----------|-----------|------------|
| **Servers** |
| Dell PowerEdge R750 or HPE ProLiant DL380 Gen11 | 2 | $8,000 | $16,000 |
| **CPU** |
| Intel Xeon Gold 6342 (24C) | 4 | $2,500 | $10,000 |
| **Memory** |
| 32GB DDR4-3200 ECC RDIMM | 32 | $150 | $4,800 |
| **Storage** |
| 1TB NVMe SSD (OS) | 4 | $200 | $800 |
| 4TB NVMe SSD (Data) | 8 | $800 | $6,400 |
| 1TB SATA SSD (Logs) | 4 | $150 | $600 |
| **RAID Controller** |
| MegaRAID 9560-16i | 2 | $1,200 | $2,400 |
| **Network** |
| 25GbE Dual-port NIC | 8 | $600 | $4,800 |
| 25GbE Switch (48-port) | 2 | $15,000 | $30,000 |
| SFP28 Transceivers | 20 | $200 | $4,000 |
| DAC Cables (3m) | 20 | $50 | $1,000 |
| **Power** |
| 10kVA UPS | 2 | $3,000 | $6,000 |
| Dual PDU | 4 | $500 | $2,000 |
| **Rack & Cabling** |
| 42U Rack | 1 | $2,000 | $2,000 |
| Cables & Misc | - | - | $1,000 |
| **Total Hardware** | | | **$91,800** |

---

## Software Stack Per VM

### Operating System
```
OS: Ubuntu 22.04 LTS Server
Kernel: 5.15+ (with RT patches for SIGTRAN)
Updates: Security patches auto-applied
```

### Container Orchestration
```
Kubernetes: v1.28+
Container Runtime: containerd 1.7+
CNI: Calico 3.26+ (with BGP support)
CSI: Rook-Ceph or GlusterFS
```

### Load Balancing
```
Layer 4: HAProxy 2.8+ or NGINX Plus
Layer 7: Istio Service Mesh
Keepalived: 2.2+ (VRRP for VIP)
```

### Databases
```
PostgreSQL: 16.x with Streaming Replication
  - Primary on Node 1
  - Synchronous Replica on Node 2
  - Automatic failover with Patroni

Redis: 7.2+ with Sentinel
  - Master on Node 1
  - Slave on Node 2
  - Auto-failover with Redis Sentinel
```

### Storage
```
Distributed FS: GlusterFS 11.0+ or Ceph Quincy
Replication: 2x (mirrored across nodes)
Volume Types:
  - Block storage for databases
  - File storage for logs
  - Object storage for backups
```

### Monitoring
```
Metrics: Prometheus + Grafana
Logs: Fluentd + Elasticsearch + Kibana
Tracing: Jaeger + OpenTelemetry
APM: Datadog or New Relic
Alerts: AlertManager + PagerDuty
```

---

## Network Configuration

### Virtual IPs (VIPs) - Keepalived

```yaml
VIP for HTTP/HTTPS: 192.168.101.100
VIP for SMPP: 192.168.101.101
VIP for SIGTRAN (SCTP): 192.168.101.102
VIP for Management: 192.168.100.100

Priority:
  Node 1: 100 (Higher)
  Node 2: 90
```

### Port Allocations

**HTTP/HTTPS**:
```
80/tcp   - HTTP (redirect to HTTPS)
443/tcp  - HTTPS
8080/tcp - HTTP Alt
8443/tcp - HTTPS Alt
```

**SMPP**:
```
2775/tcp - SMPP
2776/tcp - SMPP SSL
9900/tcp - SMPP Management
```

**SIGTRAN**:
```
2905/sctp - M3UA
2944/sctp - M2UA
2905/tcp  - M3UA over TCP (fallback)
9901/tcp  - SIGTRAN Management
```

**Kubernetes**:
```
6443/tcp  - API Server
2379-2380/tcp - etcd
10250/tcp - Kubelet
30000-32767/tcp - NodePort Services
```

**Database**:
```
5432/tcp - PostgreSQL
6379/tcp - Redis
```

**Monitoring**:
```
9090/tcp - Prometheus
3000/tcp - Grafana
9411/tcp - Jaeger
5601/tcp - Kibana
```

---

## High Availability Features

### 1. Network HA
- **VRRP**: Keepalived for VIP failover (<2s)
- **Bonding**: LACP 802.3ad for NIC redundancy
- **BGP**: Calico BGP for pod networking
- **Multi-path**: ECMP for load distribution

### 2. Storage HA
- **Replication**: Synchronous 2x replication
- **Auto-heal**: Self-healing brick replacement
- **Snapshots**: Hourly snapshots, 7-day retention
- **Backup**: Daily offsite backups

### 3. Database HA
- **PostgreSQL**: Streaming replication + Patroni
  - RPO: 0 seconds (synchronous)
  - RTO: <30 seconds
- **Redis**: Sentinel with auto-failover
  - RPO: <1 second
  - RTO: <10 seconds

### 4. Application HA
- **Pods**: Minimum 2 replicas per service
- **Anti-affinity**: Pods spread across nodes
- **Health checks**: Liveness + readiness probes
- **Rolling updates**: Zero-downtime deployments

### 5. Protocol-Specific HA

**HTTP/S**:
- HAProxy with session persistence
- Connection draining on failure
- Health checks every 2s

**SMPP**:
- Active-active connections
- Transaction IDs for deduplication
- Message queue for retry

**SIGTRAN**:
- SCTP multi-homing
- M3UA load sharing
- Automatic ASP failover

---

## Failover Scenarios

### Scenario 1: VM1 Fails
```
Time: T+0s - VM1 crashes
Time: T+2s - Keepalived detects failure, moves VIP to VM2
Time: T+5s - Kubernetes reschedules pods to VM2
Time: T+10s - All traffic routed to VM2
Time: T+30s - Database promotes replica to primary
Downtime: <30 seconds
Data Loss: 0 records (synchronous replication)
```

### Scenario 2: Physical Server 1 Fails
```
Time: T+0s - Server 1 power loss
Time: T+2s - Network detects failure, routes to Server 2
Time: T+5s - All VIPs active on Server 2
Time: T+10s - All services running on VM2
Time: T+30s - Databases promoted
Downtime: <30 seconds
Data Loss: 0 records
```

### Scenario 3: Network Partition (Split Brain)
```
Detection: Dedicated heartbeat network (eth2)
Resolution: STONITH (Shoot The Other Node In The Head)
Quorum: Requires majority (2 out of 3 with witness)
Action: Fence lower priority node
Result: Single active node, no data corruption
```

---

## Performance Characteristics

### Expected Performance (Active-Active)

**HTTP/HTTPS**:
```
Throughput: 200,000 req/s (combined)
Latency P99: <50ms
Concurrent Connections: 1,000,000
SSL/TLS: Hardware offload
```

**SMPP**:
```
Throughput: 10,000 msg/s per node (20K total)
Latency: <10ms
Concurrent Binds: 10,000
Message Queue: 10M messages
```

**SIGTRAN**:
```
MTP3 Messages: 100,000 msg/s
M3UA ASPs: 100 per node
SCTP Streams: 65,535
Latency: <5ms
```

**Database**:
```
PostgreSQL TPS: 50,000 (writes + reads)
Redis Ops/sec: 1,000,000
Storage IOPS: 500,000 (NVMe)
```

---

## Deployment Strategy

### Phase 1: Infrastructure Setup (Week 1)
1. Rack and cable servers
2. Install hypervisors (KVM/QEMU)
3. Configure network (VLANs, bonding)
4. Setup shared storage (GlusterFS)
5. Install OS on VMs

### Phase 2: Kubernetes Setup (Week 2)
1. Install Kubernetes on both nodes
2. Configure CNI (Calico with BGP)
3. Setup CSI (GlusterFS volumes)
4. Deploy monitoring stack
5. Configure anti-affinity rules

### Phase 3: Database Setup (Week 3)
1. Install PostgreSQL with Patroni
2. Configure streaming replication
3. Setup Redis with Sentinel
4. Test failover scenarios
5. Configure backups

### Phase 4: Application Deployment (Week 4)
1. Deploy OCS service (3 replicas)
2. Deploy SDP Core (3 replicas)
3. Deploy UMH Core (5 replicas)
4. Deploy other services
5. Configure load balancers

### Phase 5: Protocol Configuration (Week 5)
1. Configure SMPP endpoints
2. Setup SIGTRAN stack (M3UA)
3. Configure SSL/TLS
4. Setup VIPs with Keepalived
5. Test all protocols

### Phase 6: Testing & Validation (Week 6)
1. Load testing (200K TPS)
2. Failover testing
3. Security scanning
4. Performance benchmarking
5. Documentation

---

## Estimated Costs

### Hardware
```
Servers (2x): $16,000
CPUs (4x): $10,000
Memory (32x 32GB): $4,800
Storage (NVMe + SSD): $7,800
RAID Controllers: $2,400
Network (NICs + Switches): $38,800
Power (UPS + PDU): $8,000
Rack & Cables: $3,000
Total Hardware: $91,800
```

### Software Licenses
```
Red Hat Enterprise Linux (2 sockets x 2): $0 (using Ubuntu)
Kubernetes: $0 (open source)
HAProxy Enterprise (optional): $5,000/year
NGINX Plus (optional): $5,000/year
Monitoring (Datadog): $15/host/month x 2 x 12 = $360/year
Total Software: $0-10,000/year
```

### Services
```
Installation & Configuration: $20,000
Training: $5,000
Support (first year): $10,000
Total Services: $35,000
```

### **Grand Total**: $126,800 - $136,800

---

## Maintenance & Support

### Regular Maintenance
```
OS Updates: Monthly (automated)
Security Patches: Weekly (automated)
Kubernetes Upgrades: Quarterly
Database Maintenance: Weekly VACUUM
Storage Scrubbing: Monthly
Hardware Checks: Weekly
```

### Monitoring & Alerting
```
Uptime Checks: Every 30s
Health Checks: Every 10s
Log Rotation: Daily
Metrics Retention: 30 days
Alert Response: <5 minutes
```

### Backup Strategy
```
Databases: Hourly incremental, daily full
Configurations: On every change
Logs: 90-day retention
Offsite: Daily to remote datacenter
Recovery Time: <1 hour
```

---

**Prepared by**: Catalyst Engineering Team
**Document Version**: 1.0.0
**Last Updated**: 2025-11-25
