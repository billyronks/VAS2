$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Syncing UI configuration to $HostName..."

# 1. Upload specific changed files
$Files = @(
    "ui\dashboard-main\src\config.ts",
    "ui\dashboard-main\src\styles.css",
    "ui\dashboard-main\nginx.conf"
)

foreach ($File in $Files) {
    # Convert Windows path to ensure consistent handling
    $LocalPath = Join-Path -Path $PWD -ChildPath $File
    # Remote path relative to home
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    
    Write-Host "Uploading $File..."
    scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"
}

# 2. Rebuild
Write-Host "Rebuilding dashboard-ui..."
$RemoteCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
docker system prune -f
echo "UI Update Complete!"
"@

$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteCommand
