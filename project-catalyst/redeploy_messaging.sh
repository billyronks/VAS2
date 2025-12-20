#!/bin/bash
set -e
echo "=== Rebuilding messaging-hub ==="
cd ~/project-catalyst
rm -f services/messaging-hub/probe_smpp.go
docker compose build --no-cache messaging-hub
echo "=== Starting messaging-hub ==="
docker compose up -d messaging-hub
echo "Waiting for 10s..."
sleep 10
echo "=== Checking Logs ==="
docker compose logs messaging-hub --tail 20
echo ""
echo "=== Seeding SMPP Provider ==="
chmod +x seed_smpp.sh
./seed_smpp.sh
