$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Deploying Tailwind Setup..." -ForegroundColor Cyan

# Upload new files
scp @SshOptions -i "$KeyPath" ui\dashboard-main\package.json "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\tailwind.config.js "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\postcss.config.js "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\index.css "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\lib\utils.ts "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/lib/"

Write-Host "Installing dependencies and rebuilding..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "cd $RemoteDir/ui/dashboard-main && npm install && cd $RemoteDir && docker compose build --no-cache dashboard-ui && docker compose up -d dashboard-ui"

Write-Host "Tailwind setup complete!" -ForegroundColor Green
