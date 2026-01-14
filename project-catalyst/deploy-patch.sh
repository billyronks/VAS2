#!/bin/bash
set -e

USER="solaro"
HOST="102.217.214.105"
KEY="/Users/rolaay/Projects/VAS/id_rsa"
ARCHIVE="catalyst-patch.tar.gz"

echo "Creating patch archive..."
tar -czf "$ARCHIVE" services/smpp-gateway docker-compose.yml

echo "Patch size:"
ls -lh "$ARCHIVE"

echo "Uploading to $HOST using SSH pipe..."
cat "$ARCHIVE" | ssh -i "$KEY" -o StrictHostKeyChecking=no "$USER@$HOST" "cat > ~/$ARCHIVE"

echo "Deplying patch on remote..."
ssh -i "$KEY" -o StrictHostKeyChecking=no "$USER@$HOST" <<EOF
  mkdir -p project-catalyst
  tar -xzf $ARCHIVE -C project-catalyst
  rm $ARCHIVE
  cd project-catalyst
  
  echo "Rebuilding smpp-gateway..."
  if command -v docker-compose > /dev/null; then
    docker-compose up -d --build smpp-gateway
  else
    docker compose up -d --build smpp-gateway
  fi
EOF

rm "$ARCHIVE"
echo "Patch Deployment Complete."
