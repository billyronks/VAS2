$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Use a Here-String for safe JSON content
$JsonContent = @"
{
  "sessionId": "test-session-auth-check",
  "serviceCode": "*44004#",
  "msisdn": "2348000000000",
  "input": ""
}
"@

# 1. Write JSON to remote file
$WriteCommand = "echo '$JsonContent' > ~/test_payload.json"
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $WriteCommand

# 2. Curl using the file
$CurlCommand = "curl -s -X POST http://localhost:8094/api/v1/ingress/ussd/standard -H 'Content-Type: application/json' -d @test_payload.json"
Write-Host "Verifying Service *44004# (Safe Method)..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $CurlCommand
