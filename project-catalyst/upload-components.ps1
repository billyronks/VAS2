$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading Shadcn components..." -ForegroundColor Cyan

# Upload utils
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\lib\utils.ts "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/lib/"

# Upload UI components
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\components\ui\button.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/ui/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\components\ui\input.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/ui/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\components\ui\label.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/ui/"
scp @SshOptions -i "$KeyPath" ui\dashboard-main\src\components\ui\dialog.tsx "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/ui/"

Write-Host "Installing dependencies..." -ForegroundColor Yellow
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "cd $RemoteDir/ui/dashboard-main && npm install"

Write-Host "Components uploaded!" -ForegroundColor Green
