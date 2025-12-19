#!/bin/bash
cd ~/project-catalyst

echo "=== Seeding Service 44004 ==="
MONGO_CONTAINER=$(docker ps -q -f name=mongo)

docker exec $MONGO_CONTAINER mongosh sdp_core --eval '
db.services.updateOne(
  { service_code: "44004" },
  {
    $set: {
      name: "Default Service",
      description: "Standard SMS Service",
      service_code: "44004",
      status: "active",
      provider: "http",
      created_at: new Date(),
      updated_at: new Date()
    }
  },
  { upsert: true }
)
'

echo "=== Verifying Data ==="
docker exec $MONGO_CONTAINER mongosh catalyst --eval "db.services.find({service_code: '44004'}).toArray()"
