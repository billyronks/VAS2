$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Only rebuild dashboard-ui
$RemoteCommand = @"
cd $RemoteDir
echo "Starting Dashboard Rebuild..."
docker compose build --no-cache dashboard-ui
docker compose up -d dashboard-ui
echo "Dashboard Rebuilt and Restarted!"
"@

# Fix line endings
$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
