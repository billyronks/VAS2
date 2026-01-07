#!/bin/bash
cd ~/project-catalyst
echo "=== Docker Images (Before) ==="
docker images | grep dashboard
echo
echo "=== Building Dashboard UI ==="
docker compose build --no-cache dashboard-ui
echo "Build Exit Code: $?"
echo
echo "=== Starting Dashboard UI ==="
docker compose up -d dashboard-ui
echo "Start Exit Code: $?"
echo
echo "=== Service Status ==="
docker compose ps -a
