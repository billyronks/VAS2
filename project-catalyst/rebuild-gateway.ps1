$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

$RemoteCommand = @"
cd $RemoteDir
echo "Rebuilding interactive-gateway..."
docker compose build --no-cache interactive-gateway
docker compose up --force-recreate -d interactive-gateway
docker system prune -f
echo "Gateway Rebuilt!"
"@

$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
