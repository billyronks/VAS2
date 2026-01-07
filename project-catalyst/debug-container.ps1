$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

$RemoteCommand = @"
echo "=== File Listing ==="
docker exec project-catalyst-dashboard-ui-1 ls -R /usr/share/nginx/html/assets/

echo "=== Grep 'Dashboard' (Control) ==="
docker exec project-catalyst-dashboard-ui-1 grep -r "Dashboard" /usr/share/nginx/html/ | head -c 200

echo "=== Grep 'Service Registry' (Target) ==="
docker exec project-catalyst-dashboard-ui-1 grep -r "Service Registry" /usr/share/nginx/html/
"@

$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
