$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "start_mongo.sh" "${User}@${HostName}:${RemoteDir}/start_mongo.sh"

Write-Host "Executing script..." -ForegroundColor Cyan
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" "chmod +x ${RemoteDir}/start_mongo.sh && ${RemoteDir}/start_mongo.sh > ${RemoteDir}/mongo_start.log 2>&1"

Write-Host "Downloading log..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "${User}@${HostName}:${RemoteDir}/mongo_start.log" "mongo_output.txt"

Write-Host "Displaying log..." -ForegroundColor Cyan
cat mongo_output.txt
