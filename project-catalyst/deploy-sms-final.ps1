$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "=======================================" -ForegroundColor Cyan
Write-Host "  SMS ENHANCEMENTS DEPLOYMENT" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "[1/3] Uploading enhanced messaging-hub..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    services\messaging-hub\main.go `
    "${User}@${HostName}:${RemoteDir}/services/messaging-hub/"

Write-Host ""
Write-Host "[2/3] Rebuilding messaging-hub..." -ForegroundColor Yellow
$RebuildCommand = @"
cd $RemoteDir
docker compose build --no-cache messaging-hub
docker compose up -d messaging-hub
"@
$RebuildCommand = $RebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RebuildCommand

Write-Host ""
Write-Host "[3/3] Verifying deployment..." -ForegroundColor Yellow
$VerifyCommand = @"
cd $RemoteDir
docker ps | grep messaging-hub
echo ""
echo "✅ SMS Enhancements Deployed!"
echo ""
echo "New Features:"
echo "  - Promotional SMS (2 NGN) vs Transactional (4 NGN)"
echo "  - DND registry (auto-block promotional)"
echo "  - Bulk SMS API (up to 1000 recipients)"
echo "  - Dynamic pricing from Redis"
echo ""
echo "New Endpoints:"
echo "  POST /api/v1/messages (with message_type field)"
echo "  POST /api/v1/messages/bulk"
echo "  POST /api/v1/dnd/add"
echo "  POST /api/v1/dnd/remove"
"@
$VerifyCommand = $VerifyCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $VerifyCommand

Write-Host ""
Write-Host "=======================================" -ForegroundColor Green
Write-Host "  DEPLOYMENT COMPLETE!" -ForegroundColor Green
Write-Host "=======================================" -ForegroundColor Green
Write-Host ""
Write-Host "Test commands:" -ForegroundColor Cyan
Write-Host '  curl -X POST https://frontend.billyronks.net/api/v1/messages \' -ForegroundColor White
Write-Host '    -H "Cookie: auth_token=YOUR_TOKEN" \' -ForegroundColor White
Write-Host '    -d ''{"to":"+234...","text":"Test","message_type":"promotional"}''' -ForegroundColor White
