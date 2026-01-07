$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Debugging UI Service..." -ForegroundColor Cyan

$Cmd = @"
cd $RemoteDir
echo "--- Docker PS -a ---"
docker ps -a
echo ""
echo "--- Bringing up service ---"
docker compose up -d dashboard-ui
echo ""
echo "--- Logs ---"
docker compose logs dashboard-ui --tail 50
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
