$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Starting FORCED deployment to $HostName..."

# 1. Create Archive
Write-Host "Creating archive..."
tar --exclude='.git' --exclude='node_modules' --exclude='dist' -czf catalyst-deploy.tar.gz .

# 2. Upload
Write-Host "Uploading archive (this may take time)..."
scp @SshOptions -i "$KeyPath" catalyst-deploy.tar.gz "${User}@${HostName}:${RemoteDir}/"

# 3. Remote Build (Force No Cache for Dashboard)
Write-Host "Executing remote rebuild..."
$RemoteScript = @"
cd $RemoteDir
tar -xzf catalyst-deploy.tar.gz
# Force rebuild of dashboard-ui to pick up new React code
docker compose build --no-cache dashboard-ui
docker compose up -d
docker system prune -f
echo "Deployment successful!"
"@

# Fix line endings for remote execution
$RemoteScript = $RemoteScript -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteScript

Write-Host "Cleaning up local archive..."
Remove-Item catalyst-deploy.tar.gz
Write-Host "Done!"
