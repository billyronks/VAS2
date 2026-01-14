#!/bin/bash
set -e

USER="solaro"
HOST="102.217.214.105"
KEY="/Users/rolaay/Projects/VAS/id_rsa"
ARCHIVE="catalyst-deploy.tar.gz"

echo "Creating archive..."
# Removed exclusions for go.work and go.work.sum
tar --exclude='.git' --exclude='node_modules' --exclude='*/node_modules' --exclude='bin' --exclude='*/bin' --exclude='tmp' --exclude='*.exe' --exclude='vendor' --exclude='*/vendor' --exclude="$ARCHIVE" -czf "$ARCHIVE" .

echo "Uploading to $HOST..."
scp -i "$KEY" -o StrictHostKeyChecking=no "$ARCHIVE" "$USER@$HOST:~/$ARCHIVE"

echo "Deploying on remote..."
ssh -i "$KEY" -o StrictHostKeyChecking=no "$USER@$HOST" <<EOF
  mkdir -p project-catalyst
  tar -xzf $ARCHIVE -C project-catalyst
  rm $ARCHIVE
  cd project-catalyst
  
  echo "Rebuilding and recreating smpp-gateway..."
  if command -v docker-compose > /dev/null; then
    docker-compose up -d --build smpp-gateway
  else
    docker compose up -d --build smpp-gateway
  fi
EOF

rm "$ARCHIVE"
echo "Deployment Complete."
