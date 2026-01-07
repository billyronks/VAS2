$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Reverting Services.tsx to dummy..." -ForegroundColor Cyan
$DummyServices = @"
import React from 'react';
export default function ServicesPage() {
    return <div>Services Page (Maintenance)</div>;
}
"@
$DummyServices | Set-Content -Path "ui\dashboard-main\src\pages\Services.tsx"

Write-Host "Uploading..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Services.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

Write-Host "Cleaning node_modules on remote..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "rm -rf $RemoteDir/ui/dashboard-main/node_modules"

Write-Host "Triggering build..." -ForegroundColor Yellow
$BuildCmd = @"
cd $RemoteDir
docker compose up -d --build --no-deps dashboard-ui
docker ps | grep dashboard-ui
"@
$BuildCmd = $BuildCmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BuildCmd

Write-Host "✅ Clean build triggered." -ForegroundColor Green
