#!/bin/bash
set -e

USER="solaro"
HOST="102.217.214.105"
KEY="/Users/rolaay/Projects/VAS/id_rsa"
ARCHIVE="catalyst-patch.tar.gz"

echo "Creating patch archive..."
tar -czf "$ARCHIVE" services/smpp-gateway services/interactive-gateway ui/dashboard-main docker-compose.yml


echo "Deploying in single connection..."
cat "$ARCHIVE" | ssh -i "$KEY" -o StrictHostKeyChecking=no -o ConnectTimeout=60 -o ServerAliveInterval=60 "$USER@$HOST" "
  cat > patch.tar.gz
  mkdir -p project-catalyst
  tar -xzf patch.tar.gz -C project-catalyst
  rm patch.tar.gz
  cd project-catalyst
  
  echo 'Rebuilding services remote...'
  if command -v docker-compose > /dev/null; then
    docker-compose up -d --build smpp-gateway interactive-gateway dashboard-ui
  else
    docker compose up -d --build smpp-gateway interactive-gateway dashboard-ui
  fi
"
echo "Deployment Complete."
