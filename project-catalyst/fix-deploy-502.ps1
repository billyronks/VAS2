$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Updating Nginx configuration..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "ui\dashboard-main\nginx.conf" "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/nginx.conf"

Write-Host "Rebuilding and deploying Dashboard UI..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up -d dashboard-ui
echo "Waiting for container start (10s)..."
sleep 10
echo "=== Container Status ==="
docker compose ps dashboard-ui
echo ""
echo "=== Last 20 Logs ==="
docker compose logs dashboard-ui --tail 20
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
