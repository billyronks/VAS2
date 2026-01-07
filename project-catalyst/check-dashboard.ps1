$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Command to check if port 3000 is listening and returning HTML
$RemoteCommand = 'if curl -s -I http://localhost:3000 | grep "200 OK"; then echo "DASHBOARD IS UP"; else echo "DASHBOARD IS DOWN or Returning Error"; docker ps | grep dashboard; fi'

ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" $RemoteCommand
