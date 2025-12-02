$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.64"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

# ProxyCommand for SSH
$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Creating test script on remote server..." -ForegroundColor Cyan

$RemoteTestScript = @"
cat <<EOF > test-sms.sh
#!/bin/bash
echo "Testing SMS Submission..."
curl -v -X POST http://localhost:8091/api/v1/messages \\
  -H "Content-Type: application/json" \\
  -d '{
    "tenantId": "test-tenant-001",
    "channel": "sms",
    "destination": "+1234567890",
    "payload": {
      "text": "Test SMS from Catalyst"
    }
  }'
echo ""
EOF
chmod +x test-sms.sh
./test-sms.sh
"@

$RemoteTestScript = $RemoteTestScript -replace "`r`n", "`n"

# Execute
ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $RemoteTestScript
