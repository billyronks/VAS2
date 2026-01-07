$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading debug script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "debug-build-start.sh" "${User}@${HostName}:${RemoteDir}/debug-build-start.sh"

Write-Host "Running debug script and capturing output..." -ForegroundColor Cyan
# Run script and redirect to file
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/debug-build-start.sh && ${RemoteDir}/debug-build-start.sh > ${RemoteDir}/debug.log 2>&1"

Write-Host "Downloading debug log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/debug.log" "debug-output.txt"

Write-Host "Displaying log content..." -ForegroundColor Cyan
cat debug-output.txt
