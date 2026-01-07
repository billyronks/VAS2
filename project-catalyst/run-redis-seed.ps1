$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading redis seed script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "seed_redis_direct.sh" "${User}@${HostName}:${RemoteDir}/seed_redis_direct.sh"

Write-Host "Running Redis Seed & Restart..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
ls -l seed_redis_direct.sh
chmod +x seed_redis_direct.sh
./seed_redis_direct.sh
find . -name "seed_redis_direct.sh"
echo "Restarting messaging-hub..."
docker compose restart messaging-hub
echo "Checking logs for loaded providers..."
sleep 5
docker compose logs messaging-hub --tail 50
"@
$Cmd = $Cmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
