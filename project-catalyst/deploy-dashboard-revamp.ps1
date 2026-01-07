$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Deploying Dashboard Revamp..." -ForegroundColor Cyan
Write-Host ""

# 1. Pricing.tsx (Restored)
Write-Host "Uploading Pricing.tsx..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Pricing.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

# 2. DND.tsx (Restored)
Write-Host "Uploading DND.tsx..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\DND.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

# 3. Services.tsx (Updated with per-service routing)
Write-Host "Uploading Services.tsx..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Services.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

# 4. Sidebar.tsx (Revamped)
Write-Host "Uploading Sidebar.tsx..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\components\Sidebar.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/"

Write-Host ""
Write-Host "Rebuilding UI..." -ForegroundColor Cyan
$BuildCmd = @"
cd $RemoteDir
docker compose up -d --build --no-deps dashboard-ui
sleep 5
docker ps | grep dashboard-ui
"@
$BuildCmd = $BuildCmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BuildCmd

Write-Host ""
Write-Host "✅ Dashboard revamp deployed!" -ForegroundColor Green
Write-Host ""
Write-Host "Changes:" -ForegroundColor Yellow
Write-Host "  ✓ Pricing page restored with full functionality" -ForegroundColor White
Write-Host "  ✓ DND Registry page restored with add/remove/search" -ForegroundColor White
Write-Host "  ✓ Services page now supports per-service External URL" -ForegroundColor White
Write-Host "  ✓ Sidebar reorganized with logical groups and icons" -ForegroundColor White
