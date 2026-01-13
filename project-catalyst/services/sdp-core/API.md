# SDP Core API

The Service Delivery Platform (SDP) Core handles global entities like Tenants and Operators.

## Base URL
`http://localhost:8090/api/v1`

## Authentication
Most endpoints require a Bearer Token (JWT).
GET/POST `/api/v1/operators` are currently open for internal use but may require auth in the future.

## Operators
Manage Mobile Network Operators (MNOs).

### List Operators
**GET** `/operators`

**Response:** `200 OK`
```json
[
  {
    "id": "op-123",
    "name": "MTN",
    "mcc": "621",
    "mnc": "30",
    "country": "Nigeria",
    "status": "active",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T12:00:00Z"
  }
]
```

### Create/Update Operator
**POST** `/operators`

**Body:**
```json
{
  "id": "optional-uuid",
  "name": "Airtel",
  "mcc": "621",
  "mnc": "20",
  "country": "Nigeria",
  "status": "active"
}
```
*Note: If `id` is provided, it updates the existing operator.*

**Response:** `201 Created`
```json
{
  "id": "generated-or-provided-uuid",
  "name": "Airtel",
  ...
}
```
