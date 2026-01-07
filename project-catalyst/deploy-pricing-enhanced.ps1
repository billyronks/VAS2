$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Deploying Enhanced Pricing Page..." -ForegroundColor Cyan
Write-Host ""

# Upload enhanced Pricing page
Write-Host "Uploading Pricing.tsx..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Pricing.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

# Upload sample data script
Write-Host "Uploading sample data script..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    populate-pricing.sh `
    "${User}@${HostName}:${RemoteDir}/"

Write-Host ""
Write-Host "Rebuilding UI..." -ForegroundColor Cyan
$BuildCmd = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up -d dashboard-ui
sleep 5
docker ps | grep dashboard-ui
"@
$BuildCmd = $BuildCmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BuildCmd

Write-Host ""
Write-Host "✅ Enhanced Pricing page deployed!" -ForegroundColor Green
Write-Host ""
Write-Host "New Features:" -ForegroundColor Yellow
Write-Host "  ✓ Sample data fallback (shows immediately)" -ForegroundColor White
Write-Host "  + Add Telco Pricing button" -ForegroundColor White
Write-Host "  + Inline editing with Save/Cancel" -ForegroundColor White
Write-Host "  ✓ Modern table design with badges" -ForegroundColor White
Write-Host "  ✓ Color-coded telco indicators" -ForegroundColor White
Write-Host ""
Write-Host "Remember to hard refresh: Ctrl+Shift+R" -ForegroundColor Cyan
