#!/bin/bash
cd ~/project-catalyst
echo "=== Service Status ==="
docker compose ps
echo
echo "=== Dashboard Logs (Last 20) ==="
docker compose logs dashboard-ui --tail 20
