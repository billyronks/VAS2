$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Single line, strict JSON
$JsonLine = '{"sessionId":"test-session-v2","serviceCode":"*44004#","msisdn":"2348000000000","input":""}'

# 1. Write JSON to remote file (using single-line to avoid newline quoting issues)
Write-Host "Creating payload file..."
$WriteCommand = "echo '$JsonLine' > ~/test_payload_v2.json"
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $WriteCommand

# 2. Verify file content (Paranoia check)
Write-Host "Verifying payload content..."
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" "cat ~/test_payload_v2.json"

# 3. Curl using the file
Write-Host "Sending Request..."
$CurlCommand = "curl -s -X POST http://localhost:8094/api/v1/ingress/ussd/standard -H 'Content-Type: application/json' -d @test_payload_v2.json"
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $CurlCommand
