$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading client.go..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "services\messaging-hub\internal\providers\smpp\client.go" "${User}@${HostName}:${RemoteDir}/services/messaging-hub/internal/providers/smpp/client.go"

Write-Host "Rebuilding Messaging Hub..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
echo "=== Rebuilding messaging-hub ==="
docker compose build --no-cache messaging-hub
echo "=== Starting messaging-hub ==="
docker compose up -d messaging-hub
echo "Waiting for 10s..."
sleep 10
echo "=== Checking Logs ==="
docker compose logs messaging-hub --tail 20
echo ""
echo "=== Seeding SMPP Provider ==="
chmod +x seed_smpp.sh
./seed_smpp.sh
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
