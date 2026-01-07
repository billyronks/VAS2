$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Compact JSON, no spaces, correct key 'input'
$Payload = '{"sessionId":"test-session-001","serviceCode":"*44004#","msisdn":"2348000000000","input":""}'

# Use strict quoting for the remote curl command
$RemoteCommand = "curl -s -X POST http://localhost:8094/api/v1/ingress/ussd/standard -H 'Content-Type: application/json' -d '$Payload'"

Write-Host "Checking Service *44004# status (Attempt 2)..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
