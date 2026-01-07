$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Check if the string "Service Registry" exists in any JS file in the nginx html directory
$RemoteCommand = 'docker exec project-catalyst-dashboard-ui-1 grep -r "Service Registry" /usr/share/nginx/html/'

Write-Host "Checking remote container for new code..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand

if ($LASTEXITCODE -eq 0) {
    Write-Host "SUCCESS: 'Service Registry' found in remote build!"
}
else {
    Write-Host "FAILURE: 'Service Registry' NOT found. Old build is running."
}
