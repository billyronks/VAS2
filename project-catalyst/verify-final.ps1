$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

# 1. SCP the file
Write-Host "Uploading payload..."
scp @SshOptions -i "$KeyPath" "payload.json" "${User}@${HostName}:~/payload.json"

# 2. Curl
Write-Host "Sending Request..."
$CurlCommand = "curl -s -X POST http://localhost:8094/api/v1/ingress/ussd/standard -H 'Content-Type: application/json' -d @payload.json"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $CurlCommand
