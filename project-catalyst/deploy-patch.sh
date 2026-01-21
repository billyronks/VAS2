#! /bin/bash
set -e

USER="solaro"
HOST="102.217.214.105"
KEY="/Users/rolaay/Projects/VAS/id_rsa"
ARCHIVE="catalyst-patch.tar.gz"

echo "Creating patch archive..."
tar -czf "$ARCHIVE" services/smpp-gateway services/interactive-gateway ui/dashboard-main docker-compose.yml .dockerignore 

echo "Patch size:"
ls -lh "$ARCHIVE"

echo "Uploading to $HOST using SSH pipe..."
cat "$ARCHIVE" | ssh -i "$KEY" -o StrictHostKeyChecking=no "$USER@$HOST" "cat > ~/$ARCHIVE"

echo "Deploying patch on remote..."
ssh -i "$KEY" -o StrictHostKeyChecking=no "$USER@$HOST" <<EOF
  mkdir -p project-catalyst
  tar -xzf $ARCHIVE -C project-catalyst
  rm $ARCHIVE
  cd project-catalyst
  
  echo "Rebuilding UI, SMPP Gateway, and Interactive Gateway..."
  if command -v docker-compose > /dev/null; then
    docker-compose up -d --build smpp-gateway dashboard-ui interactive-gateway smpp-simulator
  else
    docker compose up -d --build smpp-gateway dashboard-ui interactive-gateway smpp-simulator
  fi
EOF

rm "$ARCHIVE"
echo "Patch Deployment Complete."
