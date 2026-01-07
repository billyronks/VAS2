$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Syncing UI files..." -ForegroundColor Cyan

# 1. Sidebar (Sanitized)
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\components\Sidebar.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/"

# 2. Services (Updated with USSD)
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Services.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

Write-Host "Files uploaded. Rebuilding container..." -ForegroundColor Yellow

$RebuildCommand = @"
cd $RemoteDir
docker compose up -d --build --no-deps dashboard-ui
docker ps | grep dashboard-ui
"@
$RebuildCommand = $RebuildCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RebuildCommand

Write-Host ""
Write-Host "✅ Deployment triggered." -ForegroundColor Green
