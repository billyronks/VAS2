$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Deploying Shadcn Migration..." -ForegroundColor Cyan

# Upload migrated Pricing page
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\pages\Pricing.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/pages/"

# Upload vite config
scp @SshOptions -i "$KeyPath" ui\dashboard-main\vite.config.ts "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"

Write-Host "Rebuilding with Tailwind..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "cd $RemoteDir && docker compose build --no-cache dashboard-ui && docker compose up -d dashboard-ui"

Write-Host "Deployment complete!" -ForegroundColor Green
