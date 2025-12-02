$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.64"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

# ProxyCommand for SSH
$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Copying test script to remote server..." -ForegroundColor Cyan

# Copy script
scp @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" `
    "test-sms.sh" `
    "${User}@${HostName}:${RemoteDir}/test-sms.sh"

# Execute
Write-Host "Executing test script..." -ForegroundColor Yellow
$RemoteCommand = "chmod +x ${RemoteDir}/test-sms.sh && ${RemoteDir}/test-sms.sh"
ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $RemoteCommand
