$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading check script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "check-data.sh" "${User}@${HostName}:${RemoteDir}/check-data.sh"

Write-Host "Running check script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/check-data.sh && ${RemoteDir}/check-data.sh > ${RemoteDir}/data.log 2>&1"

Write-Host "Downloading log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/data.log" "data-output.txt"

Write-Host "Displaying log..." -ForegroundColor Cyan
cat data-output.txt
