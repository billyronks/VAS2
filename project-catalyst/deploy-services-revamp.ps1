$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "🎨 Deploying Revamped Services Table..."
Write-Host ""

$LocalPath = "ui\dashboard-main\src\pages\Services.tsx"
$RemoteFilePath = "project-catalyst/ui/dashboard-main/src/pages/Services.tsx"

Write-Host "Uploading Services.tsx..."
scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"

Write-Host "`nRebuilding dashboard-ui..."
$RemoteCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
echo "✨ Services Table Revamp Complete!"
"@
$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteCommand
