$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")
$LocalFile = "services\sdp-core\main.go"
$RemoteFile = "services/sdp-core/main.go"

Write-Host "Uploading main.go..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "$LocalFile" "${User}@${HostName}:${RemoteDir}/${RemoteFile}"

Write-Host "Rebuilding sdp-core..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
echo "=== Building sdp-core ==="
docker compose build --no-cache sdp-core
echo "=== Restarting sdp-core ==="
docker compose up -d sdp-core
echo "Waiting for 5s..."
sleep 5
echo "=== Container Status ==="
docker compose ps sdp-core
echo "=== Logs (Last 20) ==="
docker compose logs sdp-core --tail 20
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
