$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.64"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

# ProxyCommand for SSH
$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Copying updated umh-core/main.go to remote server..." -ForegroundColor Cyan

# Copy umh-core/main.go
scp @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" `
    "services\umh-core\main.go" `
    "${User}@${HostName}:${RemoteDir}/services/umh-core/main.go"

# Rebuild and restart umh-core service
Write-Host "Rebuilding and restarting umh-core service..." -ForegroundColor Yellow
$RemoteScript = @"
cd project-catalyst
docker compose up -d --build --force-recreate --no-deps umh-core
echo "Waiting for service to start..."
sleep 8
echo ""
echo "=== Service Logs ==="
docker compose logs umh-core --tail=30
echo ""
echo "=== Service Status ==="
docker compose ps umh-core
echo ""
echo "=== Health Check Test ==="
curl -s http://localhost:8091/healthz -w '\nHTTP Status: %{http_code}\n' || echo "Health check failed"
"@

$RemoteScript = $RemoteScript -replace "`r`n", "`n"
ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $RemoteScript

Write-Host "Done!" -ForegroundColor Green
