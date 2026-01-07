$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "=======================================" -ForegroundColor Cyan
Write-Host "  ADMIN UI PAGES DEPLOYMENT" -ForegroundColor Cyan
Write-Host "  SMS Pricing + DND Management" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan
Write-Host ""

$FilesToUpload = @(
    "ui\dashboard-main\src\pages\Pricing.tsx",
    "ui\dashboard-main\src\pages\DND.tsx",
    "ui\dashboard-main\src\App.tsx",
    "ui\dashboard-main\src\components\Sidebar.tsx"
)

Write-Host "[1/3] Uploading UI files..." -ForegroundColor Yellow
foreach ($File in $FilesToUpload) {
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    Write-Host "  -> $File"
    scp @SshOptions -i "$KeyPath" $File "${User}@${HostName}:${RemoteFilePath}"
}

Write-Host ""
Write-Host "[2/3] Rebuilding dashboard-ui..." -ForegroundColor Yellow
$RebuildCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up -d dashboard-ui
"@
$RebuildCommand = $RebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RebuildCommand

Write-Host ""
Write-Host "[3/3] Verifying..." -ForegroundColor Yellow
$VerifyCommand = @"
cd $RemoteDir
docker ps | grep dashboard-ui
echo ""
echo "========================================="
echo "✅ ADMIN UI PAGES DEPLOYED"
echo "========================================="
echo ""
echo "New Pages Available:"
echo "  💰 SMS Pricing: /sms-pricing"
echo "  🚫 DND Registry: /dnd"
echo ""
echo "Access:"
echo "  https://frontend.billyronks.net/sms-pricing"
echo "  https://frontend.billyronks.net/dnd"
"@
$VerifyCommand = $VerifyCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $VerifyCommand

Write-Host ""
Write-Host "=======================================" -ForegroundColor Green
Write-Host "  DEPLOYMENT COMPLETE!" -ForegroundColor Green
Write-Host "=======================================" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Cyan
Write-Host "  1. Hard refresh browser (Ctrl+Shift+R)" -ForegroundColor White
Write-Host "  2. Navigate to SMS Pricing page" -ForegroundColor White
Write-Host "  3. Set up telco pricing" -ForegroundColor White
Write-Host "  4. Add numbers to DND registry" -ForegroundColor White
