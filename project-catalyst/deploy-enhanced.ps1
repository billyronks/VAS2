$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Deploying Enhanced Dashboard..." -ForegroundColor Cyan
Write-Host ""

# 1. Collapsible Sidebar
Write-Host "Uploading Sidebar..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\components\Sidebar.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/"

# 2. Enhanced CSS
Write-Host "Uploading Enhanced CSS..." -ForegroundColor Yellow
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\styles.css `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/"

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
Write-Host "✅ Enhanced Dashboard deployed!" -ForegroundColor Green
Write-Host ""
Write-Host "New Features:" -ForegroundColor Yellow
Write-Host "  ✓ Collapsible sidebar groups (click group headers)" -ForegroundColor White
Write-Host "  ✓ Improved form label visibility" -ForegroundColor White
Write-Host "  ✓ Modern animations and hover effects" -ForegroundColor White
Write-Host "  ✓ Better visual hierarchy" -ForegroundColor White
Write-Host ""
Write-Host "Remember to hard refresh: Ctrl+Shift+R" -ForegroundColor Cyan
