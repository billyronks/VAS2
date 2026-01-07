$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Creating dummy components..." -ForegroundColor Cyan

# Dummy Pricing
$DummyPricing = @"
import React from 'react';
export default function Pricing() {
    return <div>SMS Pricing Page (Maintenance Mode)</div>;
}
"@
$DummyPricing | Set-Content -Path "ui\dashboard-main\src\pages\Pricing.tsx"

# Dummy DND
$DummyDND = @"
import React from 'react';
export default function DND() {
    return <div>DND Registry Page (Maintenance Mode)</div>;
}
"@
$DummyDND | Set-Content -Path "ui\dashboard-main\src\pages\DND.tsx"

Write-Host "Uploading files..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Pricing.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\DND.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

Write-Host "Triggering build..." -ForegroundColor Yellow
$BuildCmd = @"
cd $RemoteDir
docker compose up -d --build --no-deps dashboard-ui
"@
$BuildCmd = $BuildCmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BuildCmd

Write-Host "✅ Dummy components deployed. Check if UI loads." -ForegroundColor Green
