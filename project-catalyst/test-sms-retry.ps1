$ErrorActionPreference = "Continue"

# Configuration
$RemoteHost = "102.217.214.64"
$UMH_Port = 8091
$MaxRetries = 50
$RetryDelaySeconds = 5
$SuccessThreshold = 3  # Number of consecutive successful tests to confirm it's working

Write-Host "`n=== SMS Test Retry Loop ===" -ForegroundColor Magenta
Write-Host "Target: ${RemoteHost}:${UMH_Port}" -ForegroundColor Magenta
Write-Host "Max Retries: $MaxRetries" -ForegroundColor Magenta
Write-Host "Delay: $RetryDelaySeconds seconds" -ForegroundColor Magenta
Write-Host "Success Threshold: $SuccessThreshold consecutive passes`n" -ForegroundColor Magenta

$attempt = 0
$consecutiveSuccesses = 0
$totalSuccesses = 0
$totalFailures = 0

function Test-SMSSubmission {
    param(
        [string]$TargetHost,
        [int]$Port,
        [int]$AttemptNumber
    )
    
    Write-Host "`n[Attempt $AttemptNumber] Testing SMS submission..." -ForegroundColor Yellow
    Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray
    
    # First check if the service is healthy
    try {
        Write-Host "  -> Checking UMH health endpoint..." -ForegroundColor Cyan
        $healthUrl = "http://${TargetHost}:${Port}/healthz"
        $healthResponse = Invoke-WebRequest -Uri $healthUrl -Method GET -TimeoutSec 5 -UseBasicParsing
        
        if ($healthResponse.StatusCode -ge 200 -and $healthResponse.StatusCode -lt 300) {
            Write-Host "  [PASS] Health check (Status: $($healthResponse.StatusCode))" -ForegroundColor Green
        }
        else {
            Write-Host "  [FAIL] Health check (Status: $($healthResponse.StatusCode))" -ForegroundColor Red
            return $false
        }
    }
    catch {
        Write-Host "  [FAIL] Health check: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
    
    # Now submit SMS message
    try {
        Write-Host "  -> Submitting SMS message..." -ForegroundColor Cyan
        
        $smsPayload = @{
            tenantId    = "test-tenant-001"
            channel     = "sms"
            destination = "+1234567890"
            payload     = @{
                text = "Test SMS #$AttemptNumber from Catalyst - $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
            }
        }
        
        $messageUrl = "http://${TargetHost}:${Port}/api/v1/messages"
        $body = ($smsPayload | ConvertTo-Json -Depth 10)
        
        $response = Invoke-WebRequest `
            -Uri $messageUrl `
            -Method POST `
            -Headers @{"Content-Type" = "application/json" } `
            -Body $body `
            -TimeoutSec 10 `
            -UseBasicParsing
        
        if ($response.StatusCode -ge 200 -and $response.StatusCode -lt 300) {
            Write-Host "  [PASS] SMS submitted (Status: $($response.StatusCode))" -ForegroundColor Green
            Write-Host "  Response: $($response.Content)" -ForegroundColor Cyan
            return $true
        }
        else {
            Write-Host "  [FAIL] SMS submission (Status: $($response.StatusCode))" -ForegroundColor Red
            Write-Host "  Response: $($response.Content)" -ForegroundColor Yellow
            return $false
        }
    }
    catch {
        Write-Host "  [FAIL] SMS submission: $($_.Exception.Message)" -ForegroundColor Red
        if ($_.Exception.Response) {
            $statusCode = $_.Exception.Response.StatusCode.value__
            Write-Host "  Status Code: $statusCode" -ForegroundColor Yellow
        }
        return $false
    }
}

# Main retry loop
while ($attempt -lt $MaxRetries) {
    $attempt++
    
    $success = Test-SMSSubmission -TargetHost $RemoteHost -Port $UMH_Port -AttemptNumber $attempt
    
    if ($success) {
        $totalSuccesses++
        $consecutiveSuccesses++
        
        Write-Host "`n[SUCCESS] Test PASSED (Consecutive: $consecutiveSuccesses)" -ForegroundColor Green
        
        if ($consecutiveSuccesses -ge $SuccessThreshold) {
            Write-Host "`n============================================================" -ForegroundColor Green
            Write-Host "SUCCESS! SMS test is working consistently!" -ForegroundColor Green
            Write-Host "============================================================" -ForegroundColor Green
            Write-Host "Consecutive successful tests: $consecutiveSuccesses" -ForegroundColor White
            Write-Host "Total attempts: $attempt" -ForegroundColor White
            Write-Host "Total successes: $totalSuccesses" -ForegroundColor White
            Write-Host "Total failures: $totalFailures" -ForegroundColor White
            Write-Host "============================================================" -ForegroundColor Green
            exit 0
        }
    }
    else {
        $totalFailures++
        $consecutiveSuccesses = 0  # Reset consecutive counter
        
        Write-Host "`n[FAILED] Test DID NOT PASS" -ForegroundColor Red
    }
    
    # Print current statistics
    Write-Host "`nCurrent Stats:" -ForegroundColor Magenta
    Write-Host "  Attempts: $attempt / $MaxRetries" -ForegroundColor White
    Write-Host "  Successes: $totalSuccesses" -ForegroundColor Green
    Write-Host "  Failures: $totalFailures" -ForegroundColor Red
    Write-Host "  Consecutive Successes: $consecutiveSuccesses / $SuccessThreshold" -ForegroundColor Yellow
    
    # If not done, wait before next attempt
    if ($attempt -lt $MaxRetries) {
        Write-Host "`nWaiting $RetryDelaySeconds seconds before next attempt..." -ForegroundColor Gray
        Start-Sleep -Seconds $RetryDelaySeconds
    }
}

# If we get here, we've exhausted all retries
Write-Host "`n============================================================" -ForegroundColor Red
Write-Host "FAILED: Unable to achieve consistent SMS functionality" -ForegroundColor Red
Write-Host "============================================================" -ForegroundColor Red
Write-Host "Total attempts: $attempt" -ForegroundColor White
Write-Host "Total successes: $totalSuccesses" -ForegroundColor White
Write-Host "Total failures: $totalFailures" -ForegroundColor White
Write-Host "Consecutive successes achieved: $consecutiveSuccesses / $SuccessThreshold" -ForegroundColor Yellow
Write-Host "============================================================" -ForegroundColor Red

Write-Host "`nTroubleshooting suggestions:" -ForegroundColor Yellow
Write-Host "1. Check service logs: ssh solaro@$RemoteHost 'cd project-catalyst && docker compose logs umh-core'" -ForegroundColor Gray
Write-Host "2. Verify service is running: ssh solaro@$RemoteHost 'cd project-catalyst && docker compose ps'" -ForegroundColor Gray
Write-Host "3. Check SMSC connectivity and configuration" -ForegroundColor Gray
Write-Host "4. Review firewall settings on port $UMH_Port" -ForegroundColor Gray

exit 1
