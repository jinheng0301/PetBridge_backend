# Failure drill: a process crashes (backend TRD 12.2, B8a spec 5.3 items 3 and 4).
# Kills the api or the worker while letters are being sent, restarts it from
# the same binary, and checks every accepted letter ends up delivered and
# translated. Run the API and worker as built binaries (go build -o ...), on
# petbridge_drill with AI_PROVIDER=fake and the drill Redis; the restarted
# process inherits this shell's environment.
# Usage: powershell -File scripts\drill-kill.ps1 -Process api-b8a -Exe tmp\api-b8a.exe
param(
    [Parameter(Mandatory = $true)][string]$Process,
    [Parameter(Mandatory = $true)][string]$Exe
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\drill.ps1"

[void](Get-DrillRedisPort) # refuses the everyday 6379 Redis
$exePath = (Resolve-Path $Exe).Path
if (-not (Get-Process -Name $Process -ErrorAction SilentlyContinue)) { throw "no running process named $Process" }

Write-Check 'API ready before' ((Get-ReadyStatus) -eq 'ok')
$pair = New-DrillPair
$texts = @()
for ($i = 0; $i -lt 3; $i++) { $t = "kill $Process before $i $([guid]::NewGuid())"; $texts += $t; [void](Send-Letter $pair $t) }

Write-Host "killing $Process..."
Stop-Process -Name $Process -Force
Start-Sleep -Seconds 2
$down = Send-Letter $pair "kill $Process while down"
Write-Host "send while $Process is down: status $($down.Status) (0 = connection refused)"
if ($down.Status -eq 202) { $texts += "kill $Process while down" }

Write-Host "restarting $Process..."
$logDir = Split-Path $exePath
Start-Process -WindowStyle Hidden -FilePath $exePath `
    -RedirectStandardOutput (Join-Path $logDir "$Process-drill.log") -RedirectStandardError (Join-Path $logDir "$Process-drill.err")
Write-Check "$Process back, API ready within 30s" (Wait-Until { (Get-ReadyStatus) -eq 'ok' } 30)

for ($i = 0; $i -lt 2; $i++) { $t = "kill $Process after $i $([guid]::NewGuid())"; $texts += $t; [void](Send-Letter $pair $t) }
$pending = { @($texts | Where-Object { $d = Get-Delivery $pair $_; -not ($d -and $d.translation_status -eq 'done') }) }
$all = Wait-Until { (& $pending).Count -eq 0 } 60
Write-Check "every accepted letter delivered and translated ($($texts.Count))" $all ("missing: " + ((& $pending) -join ', '))
Complete-Drill
