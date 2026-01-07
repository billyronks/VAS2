#!/bin/bash
echo "=== Starting Messaging Hub ==="
docker compose up -d messaging-hub
echo "=== Container Status ==="
docker ps -a | grep messaging
echo "=== Logs (Last 50) ==="
docker compose logs messaging-hub --tail 50
