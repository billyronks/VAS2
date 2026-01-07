#!/bin/bash
echo "=== SDP Core Logs (Last 50) ==="
docker logs project-catalyst-sdp-core-1 --tail 50
echo
echo "=== Direct API Check (Port 8090 -> 8080) ==="
echo "Requesting: http://localhost:8090/api/v1/services"
curl -v http://localhost:8090/api/v1/services
echo
echo "=== Nginx Proxy Check (Port 3000 -> /api/v1/sdp/) ==="
echo "Requesting: http://localhost:3000/api/v1/sdp/services"
curl -v http://localhost:3000/api/v1/sdp/services
