$ErrorActionPreference = "Stop"

$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ServerAliveInterval=60", "-o", "ConnectTimeout=30")

Write-Host "Connecting to $HostName via $JumpHost..."

$Commands = @'
echo "--- HOST INFO ---"
hostname
whoami
id
echo "--- PATH ---"
echo $PATH
echo "--- DOCKER CHECK ---"
if command -v docker > /dev/null 2>&1; then
    echo "Docker found at: $(command -v docker)"
    docker --version
    echo "Checking permissions..."
    docker ps > /dev/null 2>&1 && echo "User has Docker access" || echo "User needs sudo for Docker"
else
    echo "Docker NOT found in PATH"
fi
echo "--- SUDO CHECK ---"
sudo -n true 2>/dev/null && echo "User has passwordless sudo" || echo "User needs password for sudo"
'@

# Fix line endings
$Commands = $Commands -replace "`r`n", "`n"

ssh @SshOptions -o "ProxyCommand=$ProxyCmd" -i "$KeyPath" "${User}@${HostName}" $Commands
