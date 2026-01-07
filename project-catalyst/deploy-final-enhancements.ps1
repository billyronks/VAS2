$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "=======================================" -ForegroundColor Cyan
Write-Host "  FINAL SMS & USSD ENHANCEMENTS" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "[1/4] Uploading messaging-hub (pricing API + telco detection)..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    services\messaging-hub\main.go `
    "${User}@${HostName}:${RemoteDir}/services/messaging-hub/"

Write-Host ""
Write-Host "[2/4] Uploading interactive-gateway (tenant USSD config)..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    services\interactive-gateway\main.go `
    "${User}@${HostName}:${RemoteDir}/services/interactive-gateway/"

Write-Host ""
Write-Host "[3/4] Rebuilding services..." -ForegroundColor Yellow
$RebuildCommand = @"
cd $RemoteDir
echo "Building messaging-hub..."
docker compose build --no-cache messaging-hub
echo "Building interactive-gateway..."
docker compose build --no-cache interactive-gateway
echo "Deploying..."
docker compose up -d messaging-hub interactive-gateway
"@
$RebuildCommand = $RebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RebuildCommand

Write-Host ""
Write-Host "[4/4] Verifying deployment..." -ForegroundColor Yellow
$VerifyCommand = @"
cd $RemoteDir
docker ps | grep -E 'messaging-hub|interactive-gateway'
echo ""
echo "========================================="
echo "✅ FINAL ENHANCEMENTS DEPLOYED"
echo "========================================="
echo ""
echo "New Features:"
echo "  1. Admin Pricing Configuration (per telco)"
echo "     - POST /api/v1/pricing/sms"
echo "     - GET  /api/v1/pricing/sms"
echo "  2. Tenant USSD URL Configuration"
echo "     - POST /api/v1/tenants/{id}/ussd-config"
echo "     - GET  /api/v1/tenants/{id}/ussd-config"
echo ""
echo "Telco Detection:"
echo "  - MTN, Airtel, Glo, 9mobile prefixes"
echo "  - Pricing: pricing:sms:{telco}:{type}"
"@
$VerifyCommand = $VerifyCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $VerifyCommand

Write-Host ""
Write-Host "=======================================" -ForegroundColor Green
Write-Host "  DEPLOYMENT COMPLETE!" -ForegroundColor Green
Write-Host "=======================================" -ForegroundColor Green
Write-Host ""
Write-Host "Test Commands:" -ForegroundColor Cyan
Write-Host ""
Write-Host "1. Set MTN promotional pricing:" -ForegroundColor White
Write-Host '  curl -X POST https://frontend.billyronks.net/api/v1/pricing/sms \' -ForegroundColor Gray
Write-Host '    -H "Cookie: auth_token=TOKEN" \' -ForegroundColor Gray
Write-Host '    -d ''{"telco":"MTN","message_type":"promotional","price":1.80}''' -ForegroundColor Gray
Write-Host ""
Write-Host "2. Get all pricing:" -ForegroundColor White
Write-Host '  curl https://frontend.billyronks.net/api/v1/pricing/sms \' -ForegroundColor Gray
Write-Host '    -H "Cookie: auth_token=TOKEN"' -ForegroundColor Gray
Write-Host ""
Write-Host "3. Configure tenant USSD URL:" -ForegroundColor White
Write-Host '  curl -X POST https://frontend.billyronks.net/api/v1/tenants/tenant-001/ussd-config \' -ForegroundColor Gray
Write-Host '    -H "Cookie: auth_token=TOKEN" \' -ForegroundColor Gray
Write-Host '    -d ''{"external_url":"https://app.com/ussd","enabled":true}''' -ForegroundColor Gray
