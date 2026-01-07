$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"

# Cat the docker-compose.yml file
ssh -i "$KeyPath" -o "ProxyCommand=$ProxyCmd" "${User}@${HostName}" "cat ${RemoteDir}/docker-compose.yml"
