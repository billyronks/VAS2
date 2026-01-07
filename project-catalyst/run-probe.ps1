$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Uploading probe..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" "services\messaging-hub\probe_smpp.go" "${User}@${HostName}:${RemoteDir}/services/messaging-hub/probe_smpp.go"

Write-Host "Running Probe..." -ForegroundColor Cyan
$Cmd = @"
cd $RemoteDir
docker run --rm -v /home/solaro/project-catalyst:/workspace -w /workspace/services/messaging-hub golang:1.24-alpine sh -c "apk add -q git && go mod tidy && go run probe_smpp.go"
"@
$Cmd = $Cmd -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $Cmd
