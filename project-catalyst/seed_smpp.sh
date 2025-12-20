#!/bin/bash
echo "=== Seeding Default SMPP Provider ==="
curl -v -X POST http://127.0.0.1:8095/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "id": "default-smpp",
    "name": "Default SMPP Binding",
    "type": "smpp",
    "isDefault": true,
    "config": {
      "addr": "localhost:2775",
      "user": "catalyst",
      "password": "password",
      "systemType": "default"
    }
  }'
echo ""
echo "=== Verifying Provider via Nginx ==="
curl http://localhost:3000/api/v1/providers
