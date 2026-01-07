$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading debug script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "debug-messaging.sh" "${User}@${HostName}:${RemoteDir}/debug-messaging.sh"

Write-Host "Running Debug..." -ForegroundColor Cyan
$Cmd = "cd $RemoteDir && chmod +x debug-messaging.sh && ./debug-messaging.sh > messaging_debug.txt 2>&1"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd

Write-Host "Downloading logs..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/messaging_debug.txt" "messaging_debug.txt"

Write-Host "Displaying logs..." -ForegroundColor Cyan
cat messaging_debug.txt
