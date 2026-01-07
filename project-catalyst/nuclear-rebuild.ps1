$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Nuclear Rebuild - Clearing ALL caches..." -ForegroundColor Red
Write-Host ""

$RebuildCommand = @"
cd $RemoteDir

# Stop and remove container
docker compose stop dashboard-ui
docker compose rm -f dashboard-ui

# Remove built images
docker rmi project-catalyst-dashboard-ui 2>/dev/null || true

# Clean build with no cache
docker compose build --no-cache --pull dashboard-ui

# Start fresh
docker compose up -d dashboard-ui

# Wait and check
sleep 5
docker ps | grep dashboard-ui
echo ""
echo "Container logs (last 20 lines):"
docker logs dashboard-ui --tail 20
"@
$RebuildCommand = $RebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RebuildCommand

Write-Host ""
Write-Host "✅ Nuclear rebuild complete!" -ForegroundColor Green
Write-Host ""
Write-Host "IMPORTANT: Hard refresh your browser:" -ForegroundColor Yellow
Write-Host "  - Windows/Linux: Ctrl+Shift+R" -ForegroundColor White
Write-Host "  - Mac: Cmd+Shift+R" -ForegroundColor White
Write-Host "  - Or open in Incognito/Private mode" -ForegroundColor White
