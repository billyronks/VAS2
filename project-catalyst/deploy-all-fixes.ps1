$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading main.go..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "services\sdp-core\main.go" "${User}@${HostName}:${RemoteDir}/services/sdp-core/main.go"

Write-Host "Uploading nginx.conf..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "ui\dashboard-main\nginx.conf" "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/nginx.conf"

Write-Host "Redeploying Services..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
echo "=== Rebuilding sdp-core ==="
docker compose build --no-cache sdp-core
echo "=== Rebuilding dashboard-ui ==="
docker compose build --no-cache dashboard-ui
echo "=== Restarting Services ==="
docker compose up -d sdp-core dashboard-ui
echo "Waiting for 10s..."
sleep 10
echo "=== API Verification ==="
echo "> Checking Direct API (8090)..."
curl -v http://localhost:8090/api/v1/services
echo ""
echo "> Checking Nginx Proxy (3000)..."
curl -v http://localhost:3000/api/v1/sdp/services
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
