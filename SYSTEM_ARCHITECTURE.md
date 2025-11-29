# UCaaS Firewall - Complete System Architecture

> **Context Update:** This architecture now defends the Alaris Labs Unified Communications Hub spanning the inVoice voice suite and omnichannel messaging connectors (SMPP, HTTPS, XMPP, WhatsApp, Instagram, Telegram, Messenger, Viber, RCS). References to the legacy USSD gateway have been replaced with omnichannel connectors.

## High-Level Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                        Unified Communications Hub                         │
│                     (Your Existing System)                       │
└───────────────────────────┬──────────────────────────────────────┘
                            │
                            │ HTTP/SMPP
                            ▼
┌──────────────────────────────────────────────────────────────────┐
│                      SMSC FIREWALL SYSTEM                        │
│                                                                  │
│  ┌────────────────────────────────────────────────────────┐    │
│  │                  FIREWALL ENGINE                        │    │
│  │                                                          │    │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │    │
│  │  │  Whitelist   │  │  Blacklist   │  │   Protocol   │ │    │
│  │  │    Check     │  │    Check     │  │  Validation  │ │    │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘ │    │
│  │         │                  │                  │         │    │
│  │         └──────────────────┼──────────────────┘         │    │
│  │                            │                            │    │
│  │         ┌──────────────────▼──────────────────┐         │    │
│  │         │     Content & Format Validation     │         │    │
│  │         └──────────────────┬──────────────────┘         │    │
│  │                            │                            │    │
│  │  ┌─────────────────────────┼─────────────────────────┐ │    │
│  │  │                         │                         │ │    │
│  │  │  ┌──────────────────┐   │   ┌──────────────────┐ │ │    │
│  │  │  │  Rate Limiting   │   │   │ Spam Detection   │ │ │    │
│  │  │  │     Engine       │   │   │     System       │ │ │    │
│  │  │  └──────────────────┘   │   └──────────────────┘ │ │    │
│  │  │                         │                         │ │    │
│  │  │  ┌──────────────────┐   │   ┌──────────────────┐ │ │    │
│  │  │  │ Fraud Detection  │   │   │  Custom Rules    │ │ │    │
│  │  │  │     Engine       │   │   │     Engine       │ │ │    │
│  │  │  └──────────────────┘   │   └──────────────────┘ │ │    │
│  │  │                         │                         │ │    │
│  │  └─────────────────────────┼─────────────────────────┘ │    │
│  │                            │                            │    │
│  │         ┌──────────────────▼──────────────────┐         │    │
│  │         │        Decision Engine              │         │    │
│  │         │  (ALLOW / BLOCK / QUARANTINE)       │         │    │
│  │         └─────────────────────────────────────┘         │    │
│  └────────────────────────────────────────────────────────┘    │
│                                                                  │
│  ┌────────────────────────────────────────────────────────┐    │
│  │                    BACKEND API                          │    │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐       │    │
│  │  │   Auth     │  │   Rules    │  │  Analytics │       │    │
│  │  │  Service   │  │  Manager   │  │   Service  │       │    │
│  │  └────────────┘  └────────────┘  └────────────┘       │    │
│  │                                                          │    │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐       │    │
│  │  │   Alert    │  │    Log     │  │  WebSocket │       │    │
│  │  │  Manager   │  │  Service   │  │   Server   │       │    │
│  │  └────────────┘  └────────────┘  └────────────┘       │    │
│  └────────────────────────────────────────────────────────┘    │
│                                                                  │
└──────────────────────┬────────────────────┬────────────────────┘
                       │                    │
                       ▼                    ▼
        ┌──────────────────────┐  ┌──────────────────────┐
        │      MongoDB         │  │       Redis          │
        │   ┌──────────────┐   │  │   ┌──────────────┐   │
        │   │  Blacklists  │   │  │   │Rate Counters │   │
        │   │  Whitelists  │   │  │   │   Sessions   │   │
        │   │    Rules     │   │  │   │    Cache     │   │
        │   │     Logs     │   │  │   │  Real-time   │   │
        │   │  Statistics  │   │  │   │   Data       │   │
        │   └──────────────┘   │  │   └──────────────┘   │
        └──────────────────────┘  └──────────────────────┘
                       │
                       ▼
        ┌──────────────────────────────────────┐
        │         Frontend Dashboard           │
        │  ┌──────────┐  ┌──────────────────┐  │
        │  │ Real-time│  │   Configuration  │  │
        │  │Monitoring│  │     Manager      │  │
        │  └──────────┘  └──────────────────┘  │
        │  ┌──────────┐  ┌──────────────────┐  │
        │  │Analytics │  │      Alerts      │  │
        │  │ Reports  │  │    Management    │  │
        │  └──────────┘  └──────────────────┘  │
        └──────────────────────────────────────┘
                       │
                       ▼
                  ┌─────────┐
                  │  Users  │
                  │(Admins, │
                  │Operators│
                  └─────────┘
```

## Message Processing Flow

```
┌─────────────┐
│   Message   │
│   Arrives   │
└──────┬──────┘
       │
       ▼
┌─────────────────────────┐
│ 1. Initial Validation   │
│    - Format check       │
│    - Protocol check     │
│    - Size validation    │
└──────┬──────────────────┘
       │
       ▼
┌─────────────────────────┐
│ 2. Whitelist Check      │ ───────► BYPASS (if whitelisted)
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 3. Blacklist Check      │ ───────► BLOCK (if blacklisted)
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 4. Rate Limit Check     │              │
│    - Per MSISDN         │              │
│    - Per Shortcode      │              │
│    - Global limit       │ ───────► BLOCK (if exceeded)
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 5. Spam Detection       │              │
│    - Keyword match      │              │
│    - Content analysis   │              │
│    - Pattern check      │ ───────► BLOCK (if spam)
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 6. Fraud Detection      │              │
│    - Behavioral check   │              │
│    - Premium numbers    │              │
│    - Anomaly detection  │ ───────► BLOCK (if fraud)
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 7. Custom Rules Check   │              │
│    - User-defined rules │              │
│    - Priority order     │ ───────► BLOCK/QUARANTINE
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 8. Logging & Stats      │              │
│    - Log decision       │              │
│    - Update counters    │              │
│    - Send to analytics  │              │
└──────┬──────────────────┘              │
       │                                 │
       ▼                                 │
┌─────────────────────────┐              │
│ 9. Decision Execution   │              │
│    - ALLOW → Forward    │ ───────────►│
│    - BLOCK → Reject     │              │
│    - QUARANTINE → Hold  │              │
└─────────────────────────┘              │
       │                                 │
       └─────────────────────────────────┘
```

## Component Details

### 1. Firewall Engine Components

#### Whitelist Manager
- **Function**: Bypass filtering for trusted entities
- **Types**: MSISDN, IMSI, Shortcode, IP
- **Features**: Temporary/permanent, priority processing

#### Blacklist Manager
- **Function**: Block known bad actors
- **Types**: MSISDN, IMSI, Shortcode, Keyword, IP
- **Features**: Expiry dates, bulk operations, import/export

#### Rate Limiting Engine
- **Function**: Prevent abuse through rate control
- **Types**: Per-source, per-destination, global
- **Algorithm**: Sliding window with burst protection
- **Configurable**: Window size, max count, action

#### Spam Detection System
- **Function**: Identify and block spam messages
- **Methods**: Keyword matching, content analysis, pattern recognition
- **Scoring**: 0-100 scale with configurable threshold
- **Actions**: Block, log, alert

#### Fraud Detection Engine
- **Function**: Detect fraudulent activities
- **Analysis**: Behavioral patterns, velocity, anomalies
- **Indicators**: Premium numbers, international routing, unusual patterns
- **Scoring**: Weighted indicators, configurable threshold

#### Custom Rules Engine
- **Function**: User-defined filtering logic
- **Conditions**: Field-based with multiple operators
- **Priority**: Ordered execution
- **Actions**: Allow, block, quarantine, modify

### 2. Backend API Services

#### Authentication Service
- JWT token management
- User session handling
- Role-based access control
- Password management

#### Rules Manager
- CRUD operations for all rule types
- Rule validation
- Priority management
- Testing interface

#### Analytics Service
- Real-time statistics
- Historical data aggregation
- Report generation
- Performance metrics

#### Alert Manager
- Event monitoring
- Notification dispatch
- Severity management
- Alert history

#### Log Service
- Message logging
- Audit trail
- Search and filter
- Log retention

### 3. Frontend Dashboard

#### Real-time Monitoring
- Live message stats
- Performance indicators
- Active alerts
- System health

#### Configuration Manager
- Blacklist/whitelist management
- Rate limit configuration
- Custom rule builder
- System settings

#### Analytics & Reports
- Traffic analysis
- Blocking statistics
- Fraud/spam reports
- Custom reports

#### Alert Management
- Alert viewing
- Acknowledgment
- History
- Configuration

### 4. Data Storage

#### MongoDB
- **Collections**: 
  - blacklists, whitelists
  - firewallRules, messageLogs
  - fraudPatterns, rateLimits
  - alerts, users, statistics
- **Features**: Indexing, TTL, aggregation

#### Redis
- **Purpose**: Caching, session storage
- **Data**: Rate counters, temporary blocks
- **Features**: High-speed access, TTL support

## Deployment Architectures

### Single Server (Development)
```
┌─────────────────────────┐
│   Single Server         │
│  ┌──────────────────┐   │
│  │   Frontend       │   │
│  │   (React)        │   │
│  ├──────────────────┤   │
│  │   Backend API    │   │
│  │   (Node.js)      │   │
│  ├──────────────────┤   │
│  │   MongoDB        │   │
│  ├──────────────────┤   │
│  │   Redis          │   │
│  └──────────────────┘   │
└─────────────────────────┘
```

### High Availability (Production)
```
             ┌──────────────┐
             │Load Balancer │
             │   (NGINX)    │
             └───────┬──────┘
                     │
      ┌──────────────┼──────────────┐
      │              │              │
      ▼              ▼              ▼
┌──────────┐   ┌──────────┐   ┌──────────┐
│Firewall 1│   │Firewall 2│   │Firewall 3│
└─────┬────┘   └─────┬────┘   └─────┬────┘
      │              │              │
      └──────────────┼──────────────┘
                     │
      ┌──────────────┼──────────────┐
      │              │              │
      ▼              ▼              ▼
┌──────────┐   ┌──────────┐   ┌──────────┐
│MongoDB 1 │   │MongoDB 2 │   │MongoDB 3 │
│(Primary) │   │(Secondary│   │(Secondary│
└──────────┘   └──────────┘   └──────────┘
      │              │              │
      └──────────────┼──────────────┘
                     │
      ┌──────────────┼──────────────┐
      │              │              │
      ▼              ▼              ▼
┌──────────┐   ┌──────────┐   ┌──────────┐
│ Redis 1  │   │ Redis 2  │   │ Redis 3  │
│(Master)  │   │(Slave)   │   │(Slave)   │
└──────────┘   └──────────┘   └──────────┘
```

## Security Layers

```
┌───────────────────────────────────────────┐
│         External Network                  │
└───────────────┬───────────────────────────┘
                │
        ┌───────▼──────┐
        │   Firewall   │  ◄─── Layer 1: Network Firewall
        │   (UFW/FW)   │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │  SSL/TLS     │  ◄─── Layer 2: Encryption
        │ Termination  │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │   NGINX      │  ◄─── Layer 3: Web Server Security
        │  (Reverse    │       (Rate limiting, Headers)
        │   Proxy)     │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │    JWT       │  ◄─── Layer 4: Authentication
        │    Auth      │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │   RBAC       │  ◄─── Layer 5: Authorization
        │(Role-based)  │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │  Input       │  ◄─── Layer 6: Validation
        │ Validation   │
        └───────┬──────┘
                │
        ┌───────▼──────┐
        │ Application  │  ◄─── Layer 7: Business Logic
        │   Logic      │
        └──────────────┘
```

## Integration Points

```
┌──────────────────┐
│  SMSC Gateway    │
└────────┬─────────┘
         │
    ┌────▼─────┐
    │ HTTP API │ ◄──── Integration Point 1
    └────┬─────┘
         │
    ┌────▼─────┐
    │   SMPP   │ ◄──── Integration Point 2
    └────┬─────┘
         │
         ▼
┌──────────────────┐
│ Firewall System  │
└──────────────────┘
         │
    ┌────▼─────┐
    │ Webhook  │ ◄──── Integration Point 3
    └────┬─────┘
         │
         ▼
┌──────────────────┐
│  Your Systems    │
│  (Monitoring,    │
│   Analytics)     │
└──────────────────┘
```

## Security Assurance Considerations

- **Design-time hardening:** the firewall engine enforces whitelists/blacklists, protocol validation, and rate-limiting before traffic reaches the SMSC core. Extend rules with tenant-aware policies and anomaly scoring to catch fraud patterns early.
- **Testing pipeline:** pair the Go-based implementation with `go vet`, unit tests, and targeted fuzzing against the HTTP/SMPP/USSD parsers. Automate replay of malicious payload corpora through CI to prevent regressions.
- **Runtime protections:** deploy instances behind WAF/NGFW controls, enable mutual TLS for partner ingress, and monitor firewall decision logs via SIEM. Containerized deployments should enable seccomp/apparmor and rotate credentials through a secrets manager.

---

**Status**: Production Ready
**Version**: 1.0.0  
**Architecture**: Microservices-ready, Scalable, Secure
