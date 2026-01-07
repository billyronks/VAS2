$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "=== DIAGNOSTIC: Service API Endpoint ==="
Write-Host ""

Write-Host "1. Checking if interactive-gateway container is running..."
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "docker ps | grep interactive-gateway"

Write-Host "`n2. Testing direct connection to interactive-gateway..."
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "curl -s http://interactive-gateway:8084/api/v1/services"

Write-Host "`n3. Testing through dashboard-ui Nginx proxy..."
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "docker exec project-catalyst-dashboard-ui-1 curl -s http://interactive-gateway:8084/api/v1/services"

Write-Host "`n4. Checking interactive-gateway logs for any errors..."
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "docker logs project-catalyst-interactive-gateway-1 --tail 20"
