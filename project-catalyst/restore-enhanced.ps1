$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Restoring stable build with Enhanced CSS..." -ForegroundColor Cyan

# Upload restored config files
scp @SshOptions -i "$KeyPath" ui\dashboard-main\package.json "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\vite.config.ts "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\styles.css "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\pages\Pricing.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

Write-Host "Rebuilding container..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "cd $RemoteDir && docker compose build --no-cache dashboard-ui && docker compose up -d dashboard-ui"

Write-Host "Recovery complete! Enhanced CSS Live." -ForegroundColor Green
