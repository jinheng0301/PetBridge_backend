# Failure drill: PostgreSQL down (backend TRD 12.2, B8a spec 5.3 item 5).
# Stopping the Windows service needs an administrator PowerShell; without one
# this script says so and stops before doing anything.
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\drill.ps1"

$service = 'postgresql-x64-16'
[void](Get-DrillRedisPort) # the drill setup only, never the shared Redis
$admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
    [Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $admin) {
    Write-Host "This drill stops the $service service and needs an administrator PowerShell."
    Write-Host "Open PowerShell as administrator, set the drill variables (runbook 3: DATABASE_URL, REDIS_URL, APP_PORT), then run: powershell -File scripts\drill-db.ps1"
    exit 2
}

Write-Check 'API ready before' ((Get-ReadyStatus) -eq 'ok')
$login = Invoke-Api 'POST' '/api/v1/auth/login/dev' '' @{ email = "drill-db-$([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())@local" }
$tok = $login.Json.data.access_token

Write-Host "stopping $service..."
Stop-Service $service
try {
    $me = Invoke-Api 'GET' '/api/v1/me' $tok
    Write-Check 'requests fail fast with 503 NOT_READY' ($me.Status -eq 503 -and $me.Json.error.code -eq 'NOT_READY' -and $me.Seconds -lt 10) ("status $($me.Status) in {0:N1}s" -f $me.Seconds)
    $hz = Invoke-Api 'GET' '/healthz'
    Write-Check '/healthz still answers' ($hz.Status -eq 200)
} finally {
    Write-Host "starting $service..."
    Start-Service $service
}

$back = Wait-Until { (Invoke-Api 'GET' '/api/v1/me' $tok).Status -eq 200 } 30
Write-Check 'requests succeed again within 30s' $back
Complete-Drill
