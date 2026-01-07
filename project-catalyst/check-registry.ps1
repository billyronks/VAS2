$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Checking SDP Core API..." -ForegroundColor Cyan
$Cmd = @"
echo "--- API: GET /api/v1/services ---"
curl -s http://localhost:8090/api/v1/services
echo ""
echo "--- API: GET /api/v1/tenants ---"
curl -s http://localhost:8090/api/v1/tenants
echo ""
echo "--- MongoDB: Check Services Collection ---"
docker exec project-catalyst-mongodb-1 mongosh catalyst --eval "db.services.find().toArray()"
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
