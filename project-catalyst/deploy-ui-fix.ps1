$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading Services.tsx..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "ui\dashboard-main\src\pages\Services.tsx" "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/Services.tsx"

Write-Host "Rebuilding dashboard-ui..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
echo "=== Rebuilding dashboard-ui ==="
docker compose build --no-cache dashboard-ui
echo "=== Restarting dashboard-ui ==="
docker compose up -d dashboard-ui
echo "Waiting for startup (5s)..."
sleep 5
echo "=== Logs (Last 20) ==="
docker compose logs dashboard-ui --tail 20
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
