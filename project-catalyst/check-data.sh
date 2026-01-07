#!/bin/bash
echo "=== Docker Containers ==="
docker ps --format "{{.Names}}"
echo
echo "=== API: GET /api/v1/services ==="
curl -s http://localhost:8090/api/v1/services
echo
echo "=== API: GET /api/v1/tenants ==="
curl -s http://localhost:8090/api/v1/tenants
echo
echo "=== MongoDB Check ==="
# Try to find the mongodb container ID dynamically
MONGO_CONTAINER=$(docker ps -q -f name=mongo)
if [ -z "$MONGO_CONTAINER" ]; then
    echo "MongoDB container not found!"
else
    echo "Found MongoDB container: $MONGO_CONTAINER"
    docker exec $MONGO_CONTAINER mongosh catalyst --eval "db.services.find().toArray()"
fi
