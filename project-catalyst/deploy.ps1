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
# We use forward slashes for paths in the OpenSSH command to be safe, or quote them.
# The ProxyCommand itself needs to run ssh.
$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
# Use array for options to avoid PowerShell quoting issues
$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Starting deployment to $HostName via $JumpHost..."

# 1. Create Archive
Write-Host "Creating local archive ($ArchiveName)..."
# Exclude heavy or unnecessary directories, and go.work files that cause module issues
tar --exclude='.git' --exclude='node_modules' --exclude='bin' --exclude='tmp' --exclude='*.exe' --exclude='go.work' --exclude='go.work.sum' --exclude=$ArchiveName -czf $ArchiveName .

if (-not (Test-Path $ArchiveName)) {
    Write-Error "Failed to create archive."
    exit 1
}

# 2. Upload Archive
Write-Host "Uploading archive to remote server..."
# Note: We use the generated ProxyCommand. 
# We need to be careful with quoting for PowerShell -> External Command.
scp @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" $ArchiveName "${User}@${HostName}:${ArchiveName}"

# 3. Execute Remote Deployment
Write-Host "Executing remote commands..."
$RemoteScript = @"
# Stop existing services if running (optional, but good for clean slate)
# docker-compose down 2>/dev/null || true

# Create directory
mkdir -p project-catalyst

# Extract archive
tar -xzf $ArchiveName -C project-catalyst

# Cleanup archive
rm $ArchiveName

# Go to directory
cd project-catalyst

# Check for Docker
echo "Checking Docker..."
echo "PATH: $PATH"
if docker --version > /dev/null 2>&1; then
    echo "Docker found: $(docker --version)"
else
    echo "WARNING: Docker command failed. PATH issue?"
    # Try absolute path fallback if needed, or just proceed and let it fail later
    # exit 1
fi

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

# FIX: Ensure Linux line endings (LF) instead of Windows (CRLF)
$RemoteScript = $RemoteScript -replace "`r`n", "`n"

# Run the script via SSH
ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $RemoteScript

# 4. Cleanup Local
Write-Host "Cleaning up local archive..."
Remove-Item $ArchiveName

Write-Host "Done!"
