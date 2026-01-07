$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Checking and fixing UI build..." -ForegroundColor Cyan
Write-Host ""

# Check for build errors  
$CheckCommand = @"
cd $RemoteDir/ui/dashboard-main
echo "=== Checking for TypeScript errors ==="
npm run build 2>&1 | tail -50
"@
$CheckCommand = $CheckCommand -replace "`r`n", "`n"

Write-Host "Building locally to check for errors..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $CheckCommand

Write-Host ""
Write-Host "If you see errors above, we need to fix them." -ForegroundColor Yellow
Write-Host "Copy the error messages and I'll fix the code." -ForegroundColor Yellow
