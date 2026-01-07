$ErrorActionPreference = "Stop"

$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Starting CLEAN deployment to $HostName..."

# 1. Create Archive (Fresh)
Write-Host "Creating archive..."
tar --exclude='.git' --exclude='node_modules' --exclude='dist' -czf catalyst-deploy-clean.tar.gz .

# 2. Upload
Write-Host "Uploading archive..."
scp @SshOptions -i "$KeyPath" catalyst-deploy-clean.tar.gz "${User}@${HostName}:${RemoteDir}/"

# 3. Remote Clean & Rebuild
Write-Host "Executing remote clean and rebuild..."
$RemoteScript = @"
cd $RemoteDir
echo "Cleaning old UI source..."
rm -rf ui/dashboard-main
echo "Extracting fresh source..."
tar -xzf catalyst-deploy-clean.tar.gz
echo "Rebuilding dashboard-ui..."
docker compose build --no-cache dashboard-ui
docker compose up --force-recreate -d dashboard-ui
docker system prune -f
echo "Clean Deployment successful!"
"@

$RemoteScript = $RemoteScript -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteScript

Write-Host "Done!"
