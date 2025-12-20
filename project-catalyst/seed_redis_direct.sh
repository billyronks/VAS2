#!/bin/bash
echo "=== Seeding SMPP via Redis Direct ==="
JSON_CONFIG='{"id":"default-smpp","name":"Default SMPP Binding","type":"smpp","isDefault":true,"config":{"addr":"197.210.3.229:10000","user":"BILL1348980Bulk","password":"password","systemType":"Bulk","sourceAddr":"Catalyst"},"created_at":"2025-12-20T20:00:00Z","updated_at":"2025-12-20T20:00:00Z"}'

# Escape quotes for shell if needed, but single quotes for shell variable helps.
# passing to docker exec requires care.
# We will write a temp lua script or just use redis-cli with arguments.

docker exec project-catalyst-dragonfly-1 redis-cli HSET providers:configs default-smpp "$JSON_CONFIG"
