# Project Catalyst API Reference

This document consolidates the public RESTful and gRPC APIs exposed by the Project Catalyst microservices. All APIs require mTLS and JWT bearer tokens issued by the Catalyst Identity Provider (IdP). The REST contracts adhere to OpenAPI 3.0 and include hyperlinks to equivalent gRPC service definitions.

## 1. REST APIs (OpenAPI 3.0)

### 1.1 Catalyst SDP Core

```yaml
openapi: 3.0.3
info:
  title: Catalyst SDP Core API
  version: 1.0.0
servers:
  - url: https://api.catalyst.example.com/sdp/v1
paths:
  /tenants:
    get:
      summary: List tenants
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Successful response
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/Tenant'
    post:
      summary: Create tenant
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TenantCreateRequest'
      responses:
        '201':
          description: Tenant created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Tenant'
  /tenants/{tenantId}/workflows:
    post:
      summary: Deploy orchestration workflow
      security:
        - bearerAuth: []
      parameters:
        - name: tenantId
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/WorkflowDefinition'
      responses:
        '202':
          description: Deployment accepted
  /partners/{partnerId}/contracts:
    put:
      summary: Update partner contract
      security:
        - bearerAuth: []
      parameters:
        - in: path
          name: partnerId
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Contract'
      responses:
        '200':
          description: Contract updated
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    Tenant:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
        status:
          type: string
          enum: [pending, active, suspended]
        createdAt:
          type: string
          format: date-time
    TenantCreateRequest:
      type: object
      required: [name, region]
      properties:
        name:
          type: string
        region:
          type: string
          description: ISO-3166-1 alpha-2 region code
        sandboxEnabled:
          type: boolean
    WorkflowDefinition:
      type: object
      properties:
        name:
          type: string
        version:
          type: string
        graph:
          type: object
          description: DAG describing orchestration steps
    Contract:
      type: object
      properties:
        model:
          type: string
          enum: [license, usage, revenue_share, hybrid]
        revenueShare:
          type: number
          format: float
        rateCard:
          type: array
          items:
            type: object
            properties:
              serviceCode:
                type: string
              pricePerUnit:
                type: number
              currency:
                type: string
```

### 1.2 Unified Messaging Hub

```yaml
openapi: 3.0.3
info:
  title: Unified Messaging Hub API
  version: 1.0.0
servers:
  - url: https://api.catalyst.example.com/umh/v1
paths:
  /routes:
    get:
      summary: List routing policies
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Routing policies
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/RoutePolicy'
    post:
      summary: Create routing policy
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RoutePolicyCreate'
      responses:
        '201':
          description: Policy created
  /messages:
    post:
      summary: Submit message for delivery
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/MessageSubmitRequest'
      responses:
        '202':
          description: Accepted for delivery
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    RoutePolicy:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
        priority:
          type: integer
        criteria:
          type: object
        actions:
          type: object
    RoutePolicyCreate:
      allOf:
        - $ref: '#/components/schemas/RoutePolicy'
        - type: object
          required: [name, priority]
    MessageSubmitRequest:
      type: object
      required: [tenantId, channel, destination, payload]
      properties:
        tenantId:
          type: string
        channel:
          type: string
          enum: [sms, rcs, whatsapp, telegram, messenger]
        destination:
          type: string
        payload:
          type: object
        metadata:
          type: object
```

### 1.3 Firewall Service

```yaml
openapi: 3.0.3
info:
  title: Messaging Firewall API
  version: 1.0.0
servers:
  - url: https://api.catalyst.example.com/firewall/v1
paths:
  /policies:
    get:
      summary: Retrieve firewall policies
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Policy set
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/FirewallPolicy'
    post:
      summary: Create/Update policy
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/FirewallPolicy'
      responses:
        '202':
          description: Accepted for evaluation
  /incidents:
    get:
      summary: Search incidents
      security:
        - bearerAuth: []
      parameters:
        - in: query
          name: severity
          schema:
            type: string
            enum: [low, medium, high]
        - in: query
          name: status
          schema:
            type: string
            enum: [open, mitigated, closed]
      responses:
        '200':
          description: Incident list
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/Incident'
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    FirewallPolicy:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
        rules:
          type: array
          items:
            type: object
            properties:
              condition:
                type: string
              action:
                type: string
                enum: [allow, block, flag]
        enabled:
          type: boolean
    Incident:
      type: object
      properties:
        id:
          type: string
        severity:
          type: string
        description:
          type: string
        detectedAt:
          type: string
          format: date-time
        status:
          type: string
```

### 1.4 Interactive Services Gateway

```yaml
openapi: 3.0.3
info:
  title: Interactive Services Gateway API
  version: 1.0.0
servers:
  - url: https://api.catalyst.example.com/interactive/v1
paths:
  /flows:
    get:
      summary: List visual flows
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Flow collection
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/Flow'
    post:
      summary: Create flow definition
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Flow'
      responses:
        '201':
          description: Flow created
  /flows/{flowId}/publish:
    post:
      summary: Publish flow to runtime
      security:
        - bearerAuth: []
      parameters:
        - in: path
          name: flowId
          required: true
          schema:
            type: string
      responses:
        '202':
          description: Publish accepted
  /sessions:
    get:
      summary: Inspect active sessions
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Active sessions
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    Flow:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
        type:
          type: string
          enum: [ussd, ivr]
        graph:
          type: object
        version:
          type: string
```

### 1.5 Compliance Service

```yaml
openapi: 3.0.3
info:
  title: Compliance Service API
  version: 1.0.0
servers:
  - url: https://api.catalyst.example.com/compliance/v1
paths:
  /audits:
    get:
      summary: Search audit records
      security:
        - bearerAuth: []
      parameters:
        - in: query
          name: tenantId
          schema:
            type: string
        - in: query
          name: actor
          schema:
            type: string
      responses:
        '200':
          description: Audit results
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/AuditRecord'
  /compliance-templates:
    get:
      summary: List compliance templates
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Template collection
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
  schemas:
    AuditRecord:
      type: object
      properties:
        id:
          type: string
        tenantId:
          type: string
        actor:
          type: string
        action:
          type: string
        createdAt:
          type: string
          format: date-time
```

## 2. gRPC Services

Project Catalyst mirrors every REST resource in its gRPC API. Service definitions are described conceptually below; `.proto` files are available within each microservice's `api/proto` directory.

- `vas.sdp.v1.OrchestrationService`
  - `ListTenants(google.protobuf.Empty) returns (Tenants)`
  - `CreateTenant(TenantCreateRequest) returns (Tenant)`
  - `DeployWorkflow(WorkflowDefinition) returns (OperationStatus)`
- `vas.umh.v1.MessagingService`
  - `SubmitMessage(MessageSubmitRequest) returns (OperationStatus)`
  - `ListRoutes(RouteFilter) returns (RoutePolicies)`
- `vas.firewall.v1.PolicyService`
  - `ListPolicies(google.protobuf.Empty) returns (Policies)`
  - `UpsertPolicy(FirewallPolicy) returns (OperationStatus)`
- `vas.interactive.v1.FlowService`
  - `ListFlows(FlowFilter) returns (Flows)`
  - `PublishFlow(FlowPublishRequest) returns (OperationStatus)`
- `vas.compliance.v1.AuditService`
  - `SearchAudits(AuditFilter) returns (AuditRecords)`

All gRPC endpoints enforce mTLS, propagate OpenTelemetry contexts, and emit structured audit events via Kafka topics.
