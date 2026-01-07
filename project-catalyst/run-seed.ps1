$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading seed script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "seed_service.sh" "${User}@${HostName}:${RemoteDir}/seed_service.sh"

Write-Host "Executing seed script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/seed_service.sh && ${RemoteDir}/seed_service.sh > ${RemoteDir}/seed.log 2>&1"

Write-Host "Downloading log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/seed.log" "seed_output.txt"

Write-Host "Displaying log..." -ForegroundColor Cyan
cat seed_output.txt
