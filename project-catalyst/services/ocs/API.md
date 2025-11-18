# OCS (Online Charging System) - API Documentation

**Version**: 2.0.0
**Base URL**: `http://localhost:8086/api/v1/ocs`
**Date**: 2025-11-18

---

## Table of Contents

1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Charging APIs](#charging-apis)
4. [Balance APIs](#balance-apis)
5. [Session APIs](#session-apis)
6. [Rating APIs](#rating-apis)
7. [Fraud Detection APIs](#fraud-detection-apis)
8. [Prediction APIs](#prediction-apis)
9. [Error Codes](#error-codes)

---

## Overview

The OCS API provides endpoints for real-time charging, balance management, and fraud detection.

**Key Features**:
- ⚡ Sub-millisecond rating (<1ms)
- 💰 Support for prepaid and postpaid
- 🤖 AI-powered dynamic pricing
- 🛡️ Real-time fraud detection
- 📊 Predictive analytics

**Performance Targets**:
- TPS: 200,000+
- Rating Latency: <1ms
- Availability: 99.999%

---

## Authentication

All API requests require authentication using JWT tokens.

```bash
Authorization: Bearer <jwt_token>
```

---

## Charging APIs

### 1. Direct Charge

Charge a subscriber immediately without session management.

**Endpoint**: `POST /api/v1/ocs/charge`

**Request Body**:
```json
{
  "subscriber_id": "sub-001",
  "service_type": "data",
  "amount": 100.50,
  "unit": "bytes",
  "metadata": {
    "location": "US-East",
    "device": "iPhone"
  }
}
```

**Response** (200 OK):
```json
{
  "transaction_id": "txn-1234567890",
  "granted": true,
  "amount_charged": 10.50,
  "remaining_balance": 89.50,
  "message": "charge successful"
}
```

**Response** (402 Payment Required):
```json
{
  "granted": false,
  "remaining_balance": 5.00,
  "message": "insufficient balance"
}
```

**Response** (403 Forbidden):
```json
{
  "error": "transaction blocked",
  "reason": ["Spending velocity 7.5x higher than normal"],
  "action": "REQUIRE_AUTHENTICATION"
}
```

**Example**:
```bash
curl -X POST http://localhost:8086/api/v1/ocs/charge \
  -H "Content-Type: application/json" \
  -d '{
    "subscriber_id": "sub-001",
    "service_type": "data",
    "amount": 100,
    "unit": "bytes"
  }'
```

---

### 2. Reserve Quota

Reserve balance for future deduction.

**Endpoint**: `POST /api/v1/ocs/reserve`

**Request Body**:
```json
{
  "subscriber_id": "sub-001",
  "service_type": "data",
  "amount": 500,
  "unit": "bytes"
}
```

**Response** (200 OK):
```json
{
  "reservation_id": "res-abc123",
  "granted": true,
  "quota_granted": 500,
  "valid_until": "2025-11-18T12:30:00Z",
  "message": "reservation successful"
}
```

---

### 3. Release Reservation

Release a quota reservation and deduct used amount.

**Endpoint**: `POST /api/v1/ocs/release`

**Request Body**:
```json
{
  "reservation_id": "res-abc123",
  "used_amount": 250
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "refunded_amount": 250,
  "message": "reservation released"
}
```

---

## Balance APIs

### 1. Check Balance

Check subscriber's current balance.

**Endpoint**: `POST /api/v1/ocs/balance/check`

**Request Body**:
```json
{
  "subscriber_id": "sub-001"
}
```

**Response** (200 OK):
```json
{
  "account": {
    "account_id": "acc-001",
    "subscriber_id": "sub-001",
    "account_type": "prepaid",
    "main_balance": 100.00,
    "bonus_balance": 10.00,
    "promotional_balance": 5.00,
    "currency": "USD",
    "status": "active",
    "buckets": [
      {
        "bucket_id": "bucket-data-001",
        "bucket_type": "data",
        "quota": 10240,
        "used": 2048,
        "remaining": 8192,
        "unit": "bytes",
        "expiry_date": "2025-12-18T00:00:00Z"
      }
    ]
  },
  "message": "balance retrieved successfully"
}
```

---

### 2. Get Balance

Retrieve balance by subscriber ID.

**Endpoint**: `GET /api/v1/ocs/balance/:subscriberId`

**Example**:
```bash
curl http://localhost:8086/api/v1/ocs/balance/sub-001
```

**Response**: Same as Check Balance

---

### 3. Top Up

Add balance to subscriber's account.

**Endpoint**: `POST /api/v1/ocs/balance/topup`

**Request Body**:
```json
{
  "subscriber_id": "sub-001",
  "amount": 50.00,
  "currency": "USD",
  "payment_method": "credit_card"
}
```

**Response** (200 OK):
```json
{
  "transaction_id": "txn-1234567890",
  "success": true,
  "new_balance": 150.00,
  "message": "top-up successful"
}
```

---

### 4. Transfer Balance

Transfer balance between subscribers.

**Endpoint**: `POST /api/v1/ocs/balance/transfer`

**Request Body**:
```json
{
  "from_subscriber_id": "sub-001",
  "to_subscriber_id": "sub-002",
  "amount": 25.00
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "transfer successful"
}
```

---

## Session APIs

### 1. Start Session

Start a new charging session (similar to Diameter CCR-Initial).

**Endpoint**: `POST /api/v1/ocs/session/start`

**Request Body**:
```json
{
  "subscriber_id": "sub-001",
  "account_id": "acc-001",
  "service_type": "data",
  "requested_quota": 1000
}
```

**Response** (200 OK):
```json
{
  "session_id": "sess-abc123",
  "granted": true,
  "quota_granted": 1000,
  "reservation_id": "res-xyz789",
  "valid_until": "2025-11-18T12:30:00Z",
  "message": "session started successfully"
}
```

---

### 2. Update Session

Update an active session with usage (similar to Diameter CCR-Update).

**Endpoint**: `POST /api/v1/ocs/session/update`

**Request Body**:
```json
{
  "session_id": "sess-abc123",
  "used_quota": 500,
  "additional_quota": 500
}
```

**Response** (200 OK):
```json
{
  "session_id": "sess-abc123",
  "success": true,
  "amount_charged": 5.00,
  "additional_granted": 500,
  "remaining_quota": 1000,
  "message": "session updated successfully"
}
```

---

### 3. Terminate Session

Terminate a charging session (similar to Diameter CCR-Terminate).

**Endpoint**: `POST /api/v1/ocs/session/terminate`

**Request Body**:
```json
{
  "session_id": "sess-abc123",
  "final_used_quota": 1200
}
```

**Response** (200 OK):
```json
{
  "session_id": "sess-abc123",
  "success": true,
  "total_charged": 12.00,
  "total_used": 1200,
  "duration": 3600000,
  "cdr": {
    "cdr_id": "cdr-123456",
    "session_id": "sess-abc123",
    "subscriber_id": "sub-001",
    "start_time": "2025-11-18T11:00:00Z",
    "end_time": "2025-11-18T12:00:00Z",
    "rated_amount": 12.00,
    "total_amount": 13.20
  },
  "message": "session terminated successfully"
}
```

---

## Rating APIs

### 1. Calculate Rate

Calculate price for given usage without charging.

**Endpoint**: `GET /api/v1/ocs/rating/calculate`

**Request Body**:
```json
{
  "service_type": "data",
  "amount": 1000,
  "subscriber_id": "sub-001"
}
```

**Response** (200 OK):
```json
{
  "rule_id": "rule-data-001",
  "base_amount": 10.00,
  "tax_amount": 1.00,
  "total_amount": 11.00,
  "currency": "USD",
  "latency": 850000
}
```

---

### 2. Create Rating Rule

Create a new pricing rule.

**Endpoint**: `POST /api/v1/ocs/rating/rule`

**Request Body**:
```json
{
  "service_type": "data",
  "pricing_model": "tiered",
  "base_rate": 0.10,
  "currency": "USD",
  "tier_rates": [
    {"from": 0, "to": 1000, "rate": 0.10},
    {"from": 1000, "to": 5000, "rate": 0.08},
    {"from": 5000, "to": -1, "rate": 0.05}
  ],
  "valid_from": "2025-11-18T00:00:00Z",
  "valid_to": "2026-11-18T00:00:00Z",
  "ai_enabled": true
}
```

**Response** (201 Created):
```json
{
  "rule_id": "rule-data-002",
  "service_type": "data",
  "pricing_model": "tiered",
  "created_at": "2025-11-18T10:00:00Z"
}
```

---

## Fraud Detection APIs

### 1. Check Fraud

Perform fraud check for a subscriber.

**Endpoint**: `GET /api/v1/ocs/fraud/check/:subscriberId`

**Example**:
```bash
curl http://localhost:8086/api/v1/ocs/fraud/check/sub-001
```

**Response** (200 OK):
```json
{
  "subscriber_id": "sub-001",
  "is_fraudulent": false,
  "risk_score": 0.25,
  "reasons": [],
  "recommended_action": "ALLOW",
  "checked_at": "2025-11-18T10:00:00Z"
}
```

**Response** (Fraudulent):
```json
{
  "subscriber_id": "sub-001",
  "is_fraudulent": true,
  "risk_score": 0.85,
  "reasons": [
    "Spending velocity 7.5x higher than normal",
    "Location 850km away from typical locations",
    "ML model detected anomalous behavior pattern"
  ],
  "recommended_action": "TEMPORARY_SUSPEND",
  "checked_at": "2025-11-18T10:00:00Z"
}
```

---

## Prediction APIs

### 1. Predict Balance Depletion

Predict when subscriber will run out of credit.

**Endpoint**: `GET /api/v1/ocs/predict/depletion/:subscriberId`

**Example**:
```bash
curl http://localhost:8086/api/v1/ocs/predict/depletion/sub-001
```

**Response** (200 OK):
```json
{
  "subscriber_id": "sub-001",
  "current_balance": 100.00,
  "predicted_depletion": "2025-11-28T10:00:00Z",
  "days_remaining": 10,
  "recommended_topup": 70.00,
  "confidence": 0.85
}
```

---

## Error Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request - Invalid input |
| 401 | Unauthorized - Missing or invalid token |
| 402 | Payment Required - Insufficient balance |
| 403 | Forbidden - Fraud detected, transaction blocked |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error |

---

## Rate Limiting

- **Global**: 100,000 requests/second
- **Per Tenant**: 1,000 requests/second
- **Per IP**: 6,000 requests/minute

---

## Data Models

### ServiceType
- `data` - Data services
- `voice` - Voice calls
- `sms` - SMS messages
- `vas` - Value Added Services
- `streaming` - Video streaming

### AccountType
- `prepaid` - Prepaid account
- `postpaid` - Postpaid account

### Unit
- `bytes` - Data in bytes
- `minutes` - Voice in minutes
- `count` - SMS count

---

## Health Check

**Endpoint**: `GET /healthz`

```bash
curl http://localhost:8086/healthz
```

**Response**:
```json
{
  "status": "healthy",
  "version": "2.0.0",
  "service": "ocs-service"
}
```

---

## Metrics

**Endpoint**: `GET :9197/metrics`

Prometheus-compatible metrics endpoint.

```bash
curl http://localhost:9197/metrics
```

---

**Version**: 2.0.0
**Last Updated**: 2025-11-18
