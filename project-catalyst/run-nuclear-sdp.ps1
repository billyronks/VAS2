$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "nuclear-sdp.sh" "${User}@${HostName}:${RemoteDir}/nuclear-sdp.sh"

Write-Host "Executing nuclear rebuild..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/nuclear-sdp.sh && ${RemoteDir}/nuclear-sdp.sh > ${RemoteDir}/nuclear_sdp.log 2>&1"

Write-Host "Downloading log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/nuclear_sdp.log" "nuclear_output.txt"

Write-Host "Displaying log..." -ForegroundColor Cyan
cat nuclear_output.txt
