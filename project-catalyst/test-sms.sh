#!/bin/bash
echo "Testing SMS Submission..."
curl -v -X POST http://localhost:8091/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "test-tenant-001",
    "channel": "sms",
    "destination": "+1234567890",
    "payload": {
      "text": "Test SMS from Catalyst"
    }
  }'
echo ""
