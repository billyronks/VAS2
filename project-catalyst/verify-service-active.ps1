$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Payload simulating a USSD request
$Payload = '{"sessionId": "test-session-001", "serviceCode": "*44004#", "msisdn": "2348000000000", "text": ""}'

# Command to curl locahost:8094 (exposed port of interactive-gateway on remote host)
$RemoteCommand = "curl -s -X POST http://localhost:8094/api/v1/ingress/ussd/standard -H 'Content-Type: application/json' -d '$Payload'"

Write-Host "Checking Service *44004# status..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
