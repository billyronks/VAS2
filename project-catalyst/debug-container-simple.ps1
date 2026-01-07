$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Simple grep commands without complex echos to avoid syntax errors
# 1. Grep Control ("Dashboard")
Write-Host "Checking for 'Dashboard' (Control)..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" "docker exec project-catalyst-dashboard-ui-1 grep -r 'Dashboard' /usr/share/nginx/html/"

# 2. Grep Target ("Service Registry")
Write-Host "Checking for 'Service Registry' (Target)..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" "docker exec project-catalyst-dashboard-ui-1 grep -r 'Service Registry' /usr/share/nginx/html/"
