$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

$LocalFile = "ui\dashboard-main\nginx.conf"
$RemoteFile = "~/project-catalyst/ui/dashboard-main/nginx.conf"

Write-Host "Uploading Nginx Config..."
scp @SshOptions -i "$KeyPath" $LocalFile "${User}@${HostName}:${RemoteFile}"

Write-Host "Verifying Remote File Content..."
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "cat $RemoteFile"
