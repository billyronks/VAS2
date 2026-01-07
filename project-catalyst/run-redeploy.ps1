$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading client.go..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "services\messaging-hub\internal\providers\smpp\client.go" "${User}@${HostName}:${RemoteDir}/services/messaging-hub/internal/providers/smpp/client.go"

Write-Host "Uploading redeploy script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "redeploy_messaging.sh" "${User}@${HostName}:${RemoteDir}/redeploy_messaging.sh"

Write-Host "Running Redeploy..." -ForegroundColor Cyan
$Cmd = "cd $RemoteDir && chmod +x redeploy_messaging.sh && ./redeploy_messaging.sh"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
