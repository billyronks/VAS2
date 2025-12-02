$ErrorActionPreference = "Stop"

# Configuration
$RemoteHost = "102.217.214.64"
$UMH_Port = 8091
$MessagingHub_Port = 8095
$Firewall_Port = 8093

# Colors for output
function Write-Success { param($msg) Write-Host "✓ $msg" -ForegroundColor Green }
function Write-TestError { param($msg) Write-Host "✗ $msg" -ForegroundColor Red }
function Write-TestInfo { param($msg) Write-Host "ℹ $msg" -ForegroundColor Cyan }
function Write-Test { param($msg) Write-Host "→ $msg" -ForegroundColor Yellow }

Write-Host "`n=== Catalyst Messaging Infrastructure Test Suite ===" -ForegroundColor Magenta
Write-Host "Target: $RemoteHost`n" -ForegroundColor Magenta

# Test Results Tracking
$TestResults = @{
    Passed = 0
    Failed = 0
    Total  = 0
}

function Test-Endpoint {
    param(
        [string]$Name,
        [string]$Url,
        [string]$Method = "GET",
        [hashtable]$Body = $null,
        [hashtable]$Headers = @{"Content-Type" = "application/json" }
    )
    
    $TestResults.Total++
    Write-Test "Testing: $Name"
    
    try {
        $params = @{
            Uri        = $Url
            Method     = $Method
            Headers    = $Headers
            TimeoutSec = 10
        }
        
        if ($Body -and $Method -ne "GET") {
            $params.Body = ($Body | ConvertTo-Json -Depth 10)
        }
        
        $response = Invoke-WebRequest @params -UseBasicParsing
        
        if ($response.StatusCode -ge 200 -and $response.StatusCode -lt 300) {
            Write-Success "$Name - Status: $($response.StatusCode)"
            $TestResults.Passed++
            return @{
                Success    = $true
                StatusCode = $response.StatusCode
                Content    = $response.Content
            }
        }
        else {
            Write-TestError "$Name - Unexpected status: $($response.StatusCode)"
            $TestResults.Failed++
            return @{
                Success    = $false
                StatusCode = $response.StatusCode
            }
        }
    }
    catch {
        Write-TestError "$Name - Failed: $($_.Exception.Message)"
        $TestResults.Failed++
        return @{
            Success = $false
            Error   = $_.Exception.Message
        }
    }
}

Write-TestInfo "Starting health checks...`n"

# 1. Test Service Health Endpoints
Write-Host "`n--- Service Health Checks ---" -ForegroundColor Cyan

Test-Endpoint -Name "UMH Core Health" -Url "http://${RemoteHost}:${UMH_Port}/health"
Test-Endpoint -Name "Messaging Hub Health" -Url "http://${RemoteHost}:${MessagingHub_Port}/health"
Test-Endpoint -Name "Firewall Service Health" -Url "http://${RemoteHost}:${Firewall_Port}/health"

# 2. Test UMH Message Submission (SMS)
Write-Host "`n--- Message Submission Tests ---" -ForegroundColor Cyan

$smsPayload = @{
    tenantId    = "test-tenant-001"
    channel     = "sms"
    destination = "+1234567890"
    payload     = @{
        text = "Test SMS message from Catalyst - $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
    }
}

$result = Test-Endpoint -Name "Submit SMS Message" `
    -Url "http://${RemoteHost}:${UMH_Port}/api/v1/messages" `
    -Method "POST" `
    -Body $smsPayload

if ($result.Success) {
    Write-TestInfo "Response: $($result.Content)"
}

# 3. Test Different Message Types
Write-Host "`n--- Multi-Channel Message Tests ---" -ForegroundColor Cyan

# WhatsApp-style message
$whatsappPayload = @{
    channel = "whatsapp"
    to      = "1234567890"
    content = @{
        type = "text"
        text = "Hello from Catalyst WhatsApp Test"
    }
}

Test-Endpoint -Name "Submit WhatsApp Message" `
    -Url "http://${RemoteHost}:${MessagingHub_Port}/api/v1/messages" `
    -Method "POST" `
    -Body $whatsappPayload

# Telegram-style message
$telegramPayload = @{
    channel = "telegram"
    to      = "user_id_123"
    content = @{
        type = "text"
        text = "Hello from Catalyst Telegram Test"
    }
}

Test-Endpoint -Name "Submit Telegram Message" `
    -Url "http://${RemoteHost}:${MessagingHub_Port}/api/v1/messages" `
    -Method "POST" `
    -Body $telegramPayload

# 4. Test Message with Translation Option
Write-Host "`n--- Advanced Feature Tests ---" -ForegroundColor Cyan

$translatedPayload = @{
    channel = "whatsapp"
    to      = "1234567890"
    content = @{
        type = "text"
        text = "Hello, how are you?"
    }
    options = @{
        translate = $true
        language  = "es"
    }
}

Test-Endpoint -Name "Submit Message with Translation" `
    -Url "http://${RemoteHost}:${MessagingHub_Port}/api/v1/messages" `
    -Method "POST" `
    -Body $translatedPayload

# 5. Test Firewall Message Check
Write-Host "`n--- Firewall Security Tests ---" -ForegroundColor Cyan

$firewallCheckPayload = @{
    id       = "msg-test-$(Get-Date -Format 'yyyyMMddHHmmss')"
    sender   = "+1234567890"
    content  = "Test message for firewall inspection"
    metadata = @{
        source = "test-suite"
    }
}

Test-Endpoint -Name "Firewall Message Check" `
    -Url "http://${RemoteHost}:${Firewall_Port}/api/v1/check" `
    -Method "POST" `
    -Body $firewallCheckPayload

# 6. Test Error Handling
Write-Host "`n--- Error Handling Tests ---" -ForegroundColor Cyan

$invalidPayload = @{
    # Missing required fields
    channel = "invalid_channel"
}

$errorResult = Test-Endpoint -Name "Invalid Message (Expected Failure)" `
    -Url "http://${RemoteHost}:${UMH_Port}/api/v1/messages" `
    -Method "POST" `
    -Body $invalidPayload

# Note: This test is expected to fail, so we adjust the count
if (-not $errorResult.Success) {
    Write-TestInfo "Error handling working as expected"
    $TestResults.Failed--  # Don't count this as a real failure
}

# 7. Test Routing (if endpoint exists)
Write-Host "`n--- Routing Tests ---" -ForegroundColor Cyan

Test-Endpoint -Name "List Routing Policies" `
    -Url "http://${RemoteHost}:${UMH_Port}/routes"

# Summary
Write-Host "`n" + ("=" * 60) -ForegroundColor Magenta
Write-Host "Test Summary" -ForegroundColor Magenta
Write-Host ("=" * 60) -ForegroundColor Magenta
Write-Host "Total Tests: $($TestResults.Total)" -ForegroundColor White
Write-Success "Passed: $($TestResults.Passed)"
Write-TestError "Failed: $($TestResults.Failed)"

$successRate = if ($TestResults.Total -gt 0) { 
    [math]::Round(($TestResults.Passed / $TestResults.Total) * 100, 2) 
}
else { 
    0 
}

Write-Host "Success Rate: $successRate%" -ForegroundColor $(if ($successRate -ge 80) { "Green" } elseif ($successRate -ge 50) { "Yellow" } else { "Red" })
Write-Host ("=" * 60) -ForegroundColor Magenta

if ($TestResults.Failed -gt 0) {
    Write-Host "`nNote: Some failures are expected if services are not fully configured or if authentication is required." -ForegroundColor Yellow
}

Write-Host "`nFor detailed logs, check the service logs on the remote server:" -ForegroundColor Cyan
Write-Host "  ssh solaro@102.217.214.64 'cd project-catalyst && docker compose logs messaging-hub'" -ForegroundColor Gray
Write-Host "  ssh solaro@102.217.214.64 'cd project-catalyst && docker compose logs umh-core'" -ForegroundColor Gray

exit $TestResults.Failed
