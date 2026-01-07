$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

$Files = @(
    "ui\dashboard-main\src\pages\Services.tsx",
    "ui\dashboard-main\src\styles.css"
)

Write-Host "Syncing Services Page Fix..."
foreach ($File in $Files) {
    $LocalPath = Join-Path -Path $PWD -ChildPath $File
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    
    Write-Host "Uploading $File..."
    scp @SshOptions -i "$KeyPath" $LocalPath "${User}@${HostName}:${RemoteFilePath}"
}

# Rebuild
Write-Host "Rebuilding dashboard-ui..."
$RemoteCommand = @"
cd $RemoteDir
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
echo "Services Page Update Complete!"
"@
$RemoteCommand = $RemoteCommand -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteCommand
