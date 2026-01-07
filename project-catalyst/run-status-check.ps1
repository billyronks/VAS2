$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading check script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "check-status.sh" "${User}@${HostName}:${RemoteDir}/check-status.sh"

Write-Host "Running check script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/check-status.sh && ${RemoteDir}/check-status.sh > ${RemoteDir}/status.log 2>&1"

Write-Host "Downloading status log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/status.log" "status-output.txt"

Write-Host "Displaying status..." -ForegroundColor Cyan
cat status-output.txt
