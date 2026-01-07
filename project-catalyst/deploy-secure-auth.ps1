$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  SECURE AUTHENTICATION DEPLOYMENT" -ForegroundColor Cyan
Write-Host "  HTTP-only Cookies + CSRF Protection" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Backend files
$BackendFiles = @(
    "services\sdp-core\main.go",
    "pkg\auth\middleware.go"
)

# Frontend files
$FrontendFiles = @(
    "ui\dashboard-main\src\pages\Tokens.tsx",
    "ui\dashboard-main\src\pages\Services.tsx"
)

Write-Host "[1/4] Uploading Backend Files..." -ForegroundColor Yellow
foreach ($File in $BackendFiles) {
    $LocalPath = Join-Path -Path $PWD -ChildPath $File
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    Write-Host "  -> $File"
    scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"
}

Write-Host ""
Write-Host "[2/4] Uploading Frontend Files..." -ForegroundColor Yellow
foreach ($File in $FrontendFiles) {
    $LocalPath = Join-Path -Path $PWD -ChildPath $File
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    Write-Host "  -> $File"
    scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"
}

Write-Host ""
Write-Host "[3/4] Rebuilding Backend Services..." -ForegroundColor Yellow
$BackendCommand = @"
cd $RemoteDir
echo "Building sdp-core..."
docker compose build --no-cache sdp-core
echo "Building interactive-gateway (uses shared auth middleware)..."
docker compose build --no-cache interactive-gateway
docker compose up -d sdp-core interactive-gateway
"@
$BackendCommand = $BackendCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BackendCommand

Write-Host ""
Write-Host "[4/4] Rebuilding Frontend..." -ForegroundColor Yellow
$FrontendCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
docker system prune -f
echo "========================================="
echo "✅ SECURE AUTHENTICATION DEPLOYED"
echo "========================================="
echo ""
echo "Next Steps:"
echo "1. Hard refresh browser (Ctrl+Shift+R)"
echo "2. Navigate to Tokens page"
echo "3. Generate new token"
echo "4. Check DevTools -> Application -> Cookies"
echo "   - Verify 'auth_token' has HttpOnly flag"
echo "5. Navigate to Service Registry"
echo "   - Services should load automatically"
"@
$FrontendCommand = $FrontendCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $FrontendCommand

Write-Host ""
Write-Host "=========================================" -ForegroundColor Green
Write-Host "  DEPLOYMENT COMPLETE!" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green
