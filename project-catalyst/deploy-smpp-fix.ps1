$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading nginx.conf..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "ui\dashboard-main\nginx.conf" "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/nginx.conf"

Write-Host "Deploying Messaging Hub & UI..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
echo "=== Rebuilding dashboard-ui ==="
docker compose build --no-cache dashboard-ui
echo "=== Starting Messaging Hub & UI ==="
docker compose up -d messaging-hub dashboard-ui
echo "Waiting for 10s..."
sleep 10
echo "=== Seeding Default SMPP Provider ==="
curl -X POST http://localhost:8095/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "id": "default-smpp",
    "name": "Default SMPP Binding",
    "type": "smpp",
    "isDefault": true,
    "config": {
      "addr": "localhost:2775",
      "user": "catalyst",
      "password": "password",
      "systemType": "default"
    }
  }'
echo ""
echo "=== Verifying Provider via Nginx ==="
curl http://localhost:3000/api/v1/providers
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
