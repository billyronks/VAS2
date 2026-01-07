$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "================================================"
Write-Host "CRITICAL FIX DEPLOYMENT"
Write-Host "1. API URL Bug (Empty base URLs)"
Write-Host "2. Label Visibility (Hardcoded colors)"
Write-Host "================================================"

$Files = @(
    "ui\dashboard-main\src\config.ts",
    "ui\dashboard-main\src\pages\Services.tsx"
)

foreach ($File in $Files) {
    $LocalPath = Join-Path -Path $PWD -ChildPath $File
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    
    Write-Host "Uploading $File..."
    scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"
}

Write-Host "`nRebuilding dashboard-ui (this may take 1-2 minutes)..."
$RemoteCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
docker system prune -f
echo "=== CRITICAL FIX DEPLOYED SUCCESSFULLY ==="
"@
$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteCommand
