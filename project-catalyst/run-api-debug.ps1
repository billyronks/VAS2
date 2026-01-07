$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading debug script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "debug-api.sh" "${User}@${HostName}:${RemoteDir}/debug-api.sh"

Write-Host "Running debug script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/debug-api.sh && ${RemoteDir}/debug-api.sh > ${RemoteDir}/api_debug.log 2>&1"

Write-Host "Downloading log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/api_debug.log" "api_debug_output.txt"

Write-Host "Displaying log..." -ForegroundColor Cyan
cat api_debug_output.txt
