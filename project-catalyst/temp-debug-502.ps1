$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Checking remote container status..." -ForegroundColor Cyan

# Use separate commands to avoid complex quoting issues
$Cmd1 = "docker ps -a | grep dashboard-ui"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd1

Write-Host "`nGetting logs..." -ForegroundColor Cyan
$Cmd2 = "docker logs dashboard-ui --tail 50"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd2
