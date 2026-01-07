$ErrorActionPreference = "Stop"

$User = "solaro"
$HostName = "102.217.214.105"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$LocalPort = 3005
$RemotePort = 3000
$JumpHost = "13.43.11.75"

Write-Host "Starting Dashboard Tunnel (Attempt 3)..."
Write-Host "  Jump Host: $JumpHost"
Write-Host "  Remote:    $HostName:0.0.0.0:$RemotePort"
Write-Host "  Local:     127.0.0.1:$LocalPort"
Write-Host ""
Write-Host "Connecting..."

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Changed remote host from 127.0.0.1 to localhost relative to remote, 
# but specifically relying on SSH to resolve "localhost" at the remote end.
# Actually, the syntax is -L local_socket:host:hostport
# We will try mapping to 127.0.0.1 expressly again but simpler.

try {
    # Using 0.0.0.0 on remote side often resolves binding issues if localhost is ambiguous
    # Syntax: -L [bind_address:]port:host:hostport
    ssh -N -v -L 127.0.0.1:${LocalPort}:127.0.0.1:${RemotePort} `
        -i "$KeyPath" `
        -o "ProxyCommand=$ProxyCmd" `
        -o "ServerAliveInterval=60" `
        -o "ExitOnForwardFailure=yes" `
        "${User}@${HostName}"
}
catch {
    Write-Error "SSH Tunnel crashed: $_"
}

Read-Host -Prompt "Tunnel stopped. Press Enter to exit"
