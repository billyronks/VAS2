$ErrorActionPreference = "Stop"

# Configuration
$User = "solaro"
$HostName = "102.217.214.105" # Direct IP
$KeyPath = "$HOME\Documents\BR\id_rsa"
$ArchiveName = "catalyst-deploy.tar.gz"

# Validate Key
if (-not (Test-Path $KeyPath)) {
    Write-Error "SSH Key not found at $KeyPath. Please ensure the key exists."
    exit 1
}

$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Starting DIRECT deployment to $HostName..."

# 1. Create Archive 
# (Skip if recent one exists/is large? No, better safe than sorry, but maybe skip for speed if unchanged? Let's recreate)
Write-Host "Creating local archive ($ArchiveName)..."
tar --exclude='.git' --exclude='node_modules' --exclude='bin' --exclude='tmp' --exclude='*.exe' --exclude='go.work' --exclude='go.work.sum' --exclude=$ArchiveName -czf $ArchiveName .

if (-not (Test-Path $ArchiveName)) {
    Write-Error "Failed to create archive."
    exit 1
}

# 2. Upload Archive
Write-Host "Uploading archive to remote server (DIRECT)..."
scp @SshOptions -i "$KeyPath" $ArchiveName "${User}@${HostName}:${ArchiveName}"

# 3. Execute Remote Deployment
Write-Host "Executing remote commands..."
$RemoteScript = @"
mkdir -p project-catalyst
tar -xzf $ArchiveName -C project-catalyst
rm $ArchiveName
cd project-catalyst

# Deploy
echo "Building and starting services..."
if command -v docker compose > /dev/null 2>&1; then
    docker compose up -d --build
    echo "Deployment successful!"
    docker compose ps
elif command -v docker-compose > /dev/null 2>&1; then
    docker-compose up -d --build
    echo "Deployment successful!"
    docker-compose ps
else
    echo "Error: Neither 'docker compose' nor 'docker-compose' found."
    exit 1
fi
"@

$RemoteScript = $RemoteScript -replace "`r`n", "`n"

# Run the script via SSH
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $RemoteScript

# 4. Cleanup Local
Write-Host "Cleaning up local archive..."
Remove-Item $ArchiveName

Write-Host "Done!"
