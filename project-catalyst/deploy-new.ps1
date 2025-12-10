$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"
$ArchiveName = "catalyst-deploy.tar.gz"

# Validate Key
if (-not (Test-Path $KeyPath)) {
    Write-Error "SSH Key not found at $KeyPath. Please ensure the key exists."
    exit 1
}

# Construct ProxyCommand for SSH/SCP
# Using forward slashes for the key path in the proxy command to avoid escaping issues in OpenSSH
$KeyPathForwardSlashes = $KeyPath -replace "\\", "/"
$ProxyCmd = "ssh -i `"$KeyPathForwardSlashes`" -o StrictHostKeyChecking=no -W %h:%p $User@$JumpHost"

# SSH Options
$SshOptions = @("-o", "StrictHostKeyChecking=no", "-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Starting deployment to $HostName via $JumpHost..." -ForegroundColor Cyan

# 1. Create Archive
Write-Host "Creating local archive ($ArchiveName)..." -ForegroundColor Yellow
# Exclude heavy or unnecessary directories
tar --exclude='.git' --exclude='node_modules' --exclude='bin' --exclude='tmp' --exclude='*.exe' --exclude=$ArchiveName --exclude='services/ocs/ocs' --exclude='services/compliance-service/compliance-service' --exclude='services/messaging-hub/messaging-hub' --exclude='services/sdp-core/sdp-core' -czf $ArchiveName .

if (-not (Test-Path $ArchiveName)) {
    Write-Error "Failed to create archive."
    exit 1
}

# 2. Upload Archive
Write-Host "Uploading archive to remote server..." -ForegroundColor Yellow
scp @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" $ArchiveName "${User}@${HostName}:${ArchiveName}"

# 3. Execute Remote Deployment
Write-Host "Executing remote commands..." -ForegroundColor Yellow
$RemoteScript = @"
# Create directory
mkdir -p project-catalyst

# Extract archive
tar -xzf $ArchiveName -C project-catalyst

# Cleanup archive
rm $ArchiveName

# Go to directory
cd project-catalyst

# Check for Docker
if ! command -v docker &> /dev/null; then
    echo "Docker not found! Please install Docker on the remote server."
    exit 1
fi

# Deploy
echo "Building and starting services..."
if command -v docker compose > /dev/null 2>&1; then
    docker compose build --no-cache compliance-service messaging-hub ocs dashboard-ui
    docker compose up -d --build
    echo "Deployment successful!"
    docker compose ps
elif command -v docker-compose > /dev/null 2>&1; then
    docker-compose build --no-cache sdp-core ocs dashboard-ui
    docker-compose up -d --build
    echo "Deployment successful!"
    docker-compose ps
else
    echo "Error: Neither 'docker compose' nor 'docker-compose' found."
    exit 1
fi
"@

# Fix line endings
$RemoteScript = $RemoteScript -replace "`r`n", "`n"

# Run the script via SSH
ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $RemoteScript

# 4. Cleanup Local
Write-Host "Cleaning up local archive..." -ForegroundColor Yellow
Remove-Item $ArchiveName

Write-Host "Done!" -ForegroundColor Green
