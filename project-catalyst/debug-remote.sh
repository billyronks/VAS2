#!/bin/bash
cd ~/project-catalyst
echo "=== Docker Compose PS ==="
docker compose ps
echo
echo "=== Dashboard Service Logs ==="
docker compose logs dashboard-ui --tail 100
echo
echo "=== Inspect Dashboard Container ==="
docker compose ps -q dashboard-ui | xargs -r docker inspect --format '{{.State.Status}} {{.State.ExitCode}} {{.State.Error}}'
