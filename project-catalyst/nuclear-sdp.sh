#!/bin/bash
cd ~/project-catalyst
echo "=== Stopping sdp-core ==="
docker compose stop sdp-core
echo "=== Removing sdp-core container ==="
docker compose rm -f sdp-core
echo "=== Removing sdp-core image ==="
docker rmi project-catalyst-sdp-core
echo "=== Rebuilding sdp-core (Nuclear) ==="
docker compose build --no-cache sdp-core
echo "=== Starting sdp-core ==="
docker compose up -d sdp-core
echo "Waiting for startup (10s)..."
sleep 10
echo "=== Logs ==="
docker compose logs sdp-core --tail 20
echo "=== API Check ==="
curl -v http://localhost:8090/api/v1/services
