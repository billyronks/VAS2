$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading seed script..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "seed_smpp.sh" "${User}@${HostName}:${RemoteDir}/seed_smpp.sh"

Write-Host "Restarting Dashboard UI..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
docker compose restart dashboard-ui
echo "Wait for dashboard..."
sleep 5
ls -l seed_smpp.sh
chmod +x seed_smpp.sh
./seed_smpp.sh
"@
$Cmd = $Cmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
