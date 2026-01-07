$ErrorActionPreference = "Stop"

$User = "solaro"
$HostName = "102.217.214.105"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$LocalPort = 3000
$RemotePort = 3000

$JumpHost = "13.43.11.75"


Write-Host "Starting SSH Tunnel to $HostName via $JumpHost..."
Write-Host "Mapping http://localhost:$LocalPort -> Remote:$RemotePort"


$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Use explicit ProxyCommand to ensure Key is used for Jump Host authentication
# This avoids the password prompt issue with -J
try {
    ssh -N -L ${LocalPort}:localhost:${RemotePort} `
        -L 8090:localhost:8090 `
        -L 8091:localhost:8091 `
        -L 8092:localhost:8092 `
        -L 8093:localhost:8093 `
        -L 8094:localhost:8094 `
        -L 8095:localhost:8095 `
        -L 8096:localhost:8096 `
        -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" -o "ServerAliveInterval=60" "${User}@${HostName}"
}
catch {
    Write-Error "SSH Tunnel crashed: $_"
}

