# How It Works: System Operation Flows

This document outlines the operational flows of the Project Catalyst platform, explaining how different components interact to deliver services.

## 1. SMPP Gateway Integration (Multi-Tenancy)

The `smpp-gateway` service acts as a bridge between the stateful SMPP protocol (used by Telcos) and the stateless HTTP architecture of the core platform. It supports dynamic, multi-tenant configurations without needing service restarts.

### How it works:

1.  **Configuration**: An Administrator adds a new **Operator** in the `SDP Core` Dashboard (e.g., via `/operators` page), providing the SMPP credentials (Host, Port, System ID, Password).
2.  **Synchronization**: The `smpp-gateway` service, via its **Manager Pool**, continuously polls `sdp-core` (default: every 30s) to check for new or updated Operator configurations.
3.  **Connection**:
    *   The Gateway automatically detects the new configuration.
    *   It initiates a persistent `bind_transceiver` connection to the specified Telco SMSC.
    *   It maintains this connection with active keep-alives (Enquire Link).
4.  **Traffic Flow**:
    *   **Inbound (MO):** Messages from the Telco are received by the Gateway and converted to HTTP `IngressRequest` payloads, then sent to the `Interactive Gateway`.
    *   **Outbound (MT):** The platform sends HTTP requests to the Gateway, which converts them to SMPP `submit_sm` PDUs and sends them to the correct Telco session.

```mermaid
sequenceDiagram
    participant Admin
    participant Core as SDP Core
    participant Pool as SMPP Manager (Gateway)
    participant Client as SMPP Client
    participant Telco as Telco SMSC

    Admin->>Core: Add Operator (SMPP Creds)
    loop Every 30s
        Pool->>Core: GET /api/v1/operators
        Core-->>Pool: Return Operator List
    end
    Pool->>Pool: Detect New Operator
    Pool->>Client: Spawn New Client
    Client->>Telco: bind_transceiver
    Telco-->>Client: bind_resp (OK)
    Note over Client, Telco: Persistent Connection Established
```

## 2. Hybrid USSD Service Flow

(Reference `ussd_flow_analysis.md` for detailed service logic)

The platform supports both HTTP (standard) and SMPP (legacy/hybrid) connections for USSD.

*   **HTTP Route:** Telco -> HTTP POST -> Interactive Gateway -> Flow Engine.
*   **SMPP Route:** Telco -> SMPP PDU -> SMPP Gateway -> HTTP POST -> Interactive Gateway -> Flow Engine.

All traffic ultimately converges at the **Interactive Gateway**, ensuring a unified logic handling regardless of the transport protocol.
