$ErrorActionPreference = "Stop"

# 1. Define Paths
$LocalPkg = "c:\Users\monad\Projects\VAS\project-catalyst\pkg\auth\middleware.go"
$RemoteDir = "~/project-catalyst/pkg/auth"
$RemoteHost = "solaro@102.217.214.105"
$JumpHost = "solaro@13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteScript = "redeploy_messaging.sh"

Write-Host "Uploading middleware.go..."
scp -i $KeyPath -o StrictHostKeyChecking=no -o ProxyCommand="ssh -i $KeyPath -W %h:%p $JumpHost" $LocalPkg "${RemoteHost}:${RemoteDir}/middleware.go"

Write-Host "Triggering remote rebuild..."
$Cmd = "cd ~/project-catalyst && ./redeploy_messaging.sh"
$Cmd = $Cmd -replace "`r`n", "`n" 

ssh -i $KeyPath -o StrictHostKeyChecking=no -o ProxyCommand="ssh -i $KeyPath -W %h:%p $JumpHost" $RemoteHost $Cmd
