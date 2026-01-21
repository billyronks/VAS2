#!/bin/bash
# PAiCore SMSC Deployment Script
# Server: 102.217.214.105
# Usage: ./deploy.sh

set -e

echo "=== PAiCore SMSC Deployment ==="

# 1. Update system
echo "[1/8] Updating system..."
sudo apt update && sudo apt upgrade -y

# 2. Install Docker if not present
echo "[2/8] Installing Docker..."
if ! command -v docker &> /dev/null; then
    curl -fsSL https://get.docker.com | sh
    sudo usermod -aG docker $USER
fi

# 3. Install Docker Compose
echo "[3/8] Installing Docker Compose..."
if ! command -v docker-compose &> /dev/null; then
    sudo apt install -y docker-compose-plugin
fi

# 4. Clone/Update project
echo "[4/8] Setting up project..."
PROJECT_DIR=~/smsc
if [ -d "$PROJECT_DIR" ]; then
    cd $PROJECT_DIR && git pull
else
    git clone https://github.com/your-org/project-catalyst.git $PROJECT_DIR
    cd $PROJECT_DIR
fi

# 5. Start infrastructure (Kafka, Redis, MongoDB)
echo "[5/8] Starting infrastructure..."
docker compose -f docker-compose.simulator.yml up -d kafka redis mongodb

# Wait for services
echo "Waiting for services to be ready..."
sleep 30

# 6. Create Kafka topics
echo "[6/8] Creating Kafka topics..."
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic pre.message --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic pre.deliver --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic cdr --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic retries --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic http.dlr --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic smpp.dlr --partitions 3 --replication-factor 1
docker exec kafka kafka-topics.sh --create --if-not-exists --bootstrap-server localhost:9092 --topic charging.sms --partitions 3 --replication-factor 1

# 7. Start SMPP Simulator
echo "[7/8] Starting SMPP Simulator..."
docker compose -f docker-compose.simulator.yml up -d smppsim mockserver kafka-ui

# 8. Build and start SMSC services
echo "[8/8] Building and starting SMSC services..."
docker compose up -d --build

echo ""
echo "=== Deployment Complete ==="
echo ""
echo "Services running:"
echo "  - Kafka:          localhost:9092"
echo "  - Kafka UI:       http://102.217.214.105:8089"
echo "  - Redis:          localhost:6379"
echo "  - MongoDB:        localhost:27017"
echo "  - SMPP Simulator: localhost:2775 (system_id: smppsim, password: password)"
echo "  - HTTP Mock:      http://102.217.214.105:1080"
echo ""
echo "SMSC Services:"
echo "  - HTTP Server:    http://102.217.214.105:8092/message"
echo "  - Broadcast:      http://102.217.214.105:8093/api/v1/broadcasts"
echo ""
echo "Test SMPP connection:"
echo "  curl -X POST http://localhost:8092/message \\"
echo "    -H 'Content-Type: application/json' \\"
echo "    -d '{\"system_id\":\"test\",\"source_addr\":\"Sender\",\"destination_addr\":\"2348012345678\",\"short_message\":\"Hello\"}'"
