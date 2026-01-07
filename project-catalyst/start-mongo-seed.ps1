$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Starting MongoDB..." -ForegroundColor Cyan

# Use single quotes for the inner script to prevent local variable expansion
$RemoteScript = @"
cd $RemoteDir
docker compose up -d mongodb
echo "Waiting for MongoDB to start (10s)..."
sleep 10
echo "=== MongoDB Container Status ==="
docker ps | grep mongo
echo ""
echo "=== Checking for Service 44004 ==="
MONGO_CONTAINER=\$(docker ps -q -f name=mongo)
docker exec \$MONGO_CONTAINER mongosh catalyst --eval "db.services.find({service_code: '44004'}).toArray()"
"@
$RemoteScript = $RemoteScript -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteScript
