#!/bin/bash
cd ~/project-catalyst
echo "=== Starting MongoDB ==="
docker compose up -d mongodb
echo "Waiting for 10s..."
sleep 10
echo
echo "=== MongoDB Container Status ==="
docker ps | grep mongo
echo
echo "=== Checking for Service 44004 ==="
MONGO_CONTAINER=$(docker ps -q -f name=mongo)
if [ -z "$MONGO_CONTAINER" ]; then
    echo "MongoDB container still not found!"
else
    echo "Container: $MONGO_CONTAINER"
    docker exec $MONGO_CONTAINER mongosh catalyst --eval "db.services.find({service_code: '44004'}).toArray()"
fi
