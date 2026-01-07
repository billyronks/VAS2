$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading debug script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "debug-remote.sh" "${User}@${HostName}:${RemoteDir}/debug-remote.sh"

Write-Host "Executing debug script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/debug-remote.sh && ${RemoteDir}/debug-remote.sh"
