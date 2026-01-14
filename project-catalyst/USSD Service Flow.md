# Hybrid USSD Service Architecture

## 1. High-Level Connectivity Flow
How different partners connect to the platform.

```mermaid
graph TD
    subgraph "External World"
        TH[Telco A (HTTP)]
        TS[Telco B (SMPP)]
        CUST[Customer X (SMPP)]
    end

    subgraph "Transport Layer (Edge)"
        IG[Interactive Gateway<br>(HTTP Ingress)]
        SG[SMPP Gateway<br>(Stateful Binds)]
    end

    subgraph "Application Layer"
        Core[SDP Core<br>(Management)]
        Flow[Flow Engine<br>(Logic)]
    end

    %% HTTP Flow
    TH -- POST /ingress/ussd --> IG
    IG -- XML/JSON --> TH

    %% SMPP Client Flow (We bind to Telco)
    SG -- bind_transceiver --> TS
    TS -- deliver_sm --> SG
    SG -- HTTP POST --> IG
    IG -- HTTP Resp --> SG
    SG -- submit_sm --> TS

    %% SMPP Server Flow (Customer binds to Us)
    CUST -- bind_transmitter --> SG
    CUST -- submit_sm --> SG
    SG -- HTTP POST --> IG
```

# Service Synchronization End-to-End Flow

```mermaid
sequenceDiagram
    participant User as Dashboard User
    participant Core as SDP Core
    participant DB as MongoDB
    participant Kafka as Redpanda (vas.events.services)
    participant Gateway as Interactive Gateway
    participant Redis as In-Memory/Redis Cache

    %% Live Sync Flow
    Note over User, Redis: Live Synchronization Flow
    User->>Core: Create/Update Service (*999#)
    Core->>DB: Persist Service Data
    Core->>Kafka: Publish Event (Topic: vas.events.services)
    
    loop Async Consumption
        Gateway->>Kafka: Consume Event
        Gateway->>Redis: Update Local Service Map
    end

    %% Bootstrap Flow
    Note over Gateway, Core: Bootstrap / Self-Healing Flow
    Gateway->>Gateway: Service Startup / Restart
    Gateway->>Core: GET /api/v1/services
    Core-->>Gateway: Return All Services
    Gateway->>Redis: Bulk Update Cache
```

### **1. Management Plane (Service Creation)**
*   **User Action:** You create a new service (e.g., `Sync Test Service 6`, Shortcode `*999#`) via the Dashboard (or API).
*   **SDP Core:**
    1.  Receives the request.
    2.  Saves the service to **MongoDB** (Persistence).
    3.  **Publishes an event** to the Kafka topic `vas.events.services` (Event-Driven Update).
    *   *Self-Correction:* If Kafka fails, the service is still saved to DB, ensuring no data loss.

### **2. Broker Layer (Redpanda)**
*   **Redpanda:** Receives the event message containing the full service profile. It buffers it for high-throughput consumption.

### **3. Runtime Plane (Interactive Gateway)**
*   **Live Sync (Consumer):**
    *   `interactive-gateway` has a persistent consumer listening to `vas.events.services`.
    *   It picks up the new message instantly (verified latency < 100ms).
    *   It updates its **In-Memory Service Map** with the new service details.
*   **Bootstrap Sync (Resilience):**
    *   If `interactive-gateway` restarts, it calls `sdp-core` API (`/api/v1/services`) to fetch **ALL** services and populate its cache.
    *   This ensures that even if a Kafka message was missed while the gateway was down, it self-heals on startup.

### **4. User Plane (USSD Execution)**
*   **User Action:** A subscriber dials `*999#`.
*   **Interactive Gateway:**
    1.  Receives the ingress request.
    2.  Looks up `*999#` in its local memory (now present!).
    3.  Verifies the **Provider** (e.g., MTN) against the Allowed Telcos list.
    4.  Locates the associated **FlowID**.
    5.  Executes the flow logic and returns the menu to the user.
