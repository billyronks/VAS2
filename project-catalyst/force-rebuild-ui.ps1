$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Forcing UI Rebuild and Cache Clear..." -ForegroundColor Cyan
Write-Host ""

$ForceRebuildCommand = @"
cd $RemoteDir
echo "Stopping dashboard-ui..."
docker compose stop dashboard-ui
docker compose rm -f dashboard-ui

echo "Rebuilding with no cache..."
docker compose build --no-cache dashboard-ui

echo "Starting dashboard-ui..."
docker compose up -d dashboard-ui

echo "Waiting for container to start..."
sleep 5

echo "Container status:"
docker ps | grep dashboard-ui

echo ""
echo "Last 20 log lines:"
docker logs dashboard-ui --tail 20
"@
$ForceRebuildCommand = $ForceRebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $ForceRebuildCommand

Write-Host ""
Write-Host "✅ Force rebuild complete!" -ForegroundColor Green
Write-Host ""
Write-Host "Next step:" -ForegroundColor Yellow
Write-Host "  1. Hard refresh browser: Ctrl+Shift+R" -ForegroundColor White
Write-Host "  2. Clear browser cache if needed" -ForegroundColor White
Write-Host "  3. Check sidebar for new menu items" -ForegroundColor White
