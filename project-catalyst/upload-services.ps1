$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading updated Services.tsx..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\pages\Services.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

Write-Host "✅ Services.tsx uploaded." -ForegroundColor Green
