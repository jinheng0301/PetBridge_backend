# Failure drill: Redis down (backend TRD 12.2, B8a spec 5.3 item 1).
# Run against an API and worker using petbridge_drill, AI_PROVIDER=fake and a
# drill Memurai on its own port (REDIS_URL, never 6379: the dev servers use it).
# Stops Memurai, checks the API degrades but letters still go through and get
# translated in-process, then starts Memurai again and checks recovery.
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\drill.ps1"

$port = Get-DrillRedisPort
Write-Check 'API ready before' ((Get-ReadyStatus) -eq 'ok')
$pair = New-DrillPair

Write-Host "stopping the drill Redis (Memurai on port $port)..."
Stop-DrillRedis $port
try {
    $deg = Wait-Until { (Get-ReadyStatus) -eq 'degraded' } 15
    Write-Check '/readyz reports degraded' $deg (Get-ReadyStatus)

    $text = "drill redis $([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
    $sent = Send-Letter $pair $text
    Write-Check 'letter accepted while Redis is down' ($sent.Status -eq 202) ("status $($sent.Status), {0:N2}s" -f $sent.Seconds)

    $done = Wait-Until { $d = Get-Delivery $pair $text; $d -and $d.translation_status -eq 'done' } 20
    $d = Get-Delivery $pair $text
    Write-Check 'translated in-process while Redis is down' $done "translation_status=$($d.translation_status)"
} finally {
    Write-Host 'starting the drill Redis again...'
    Start-DrillRedis $port
}

$back = Wait-Until { (Get-ReadyStatus) -eq 'ok' } 30
Write-Check '/readyz back to ok within 30s' $back (Get-ReadyStatus)
$text2 = "drill redis after $([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
$sent2 = Send-Letter $pair $text2
$done2 = Wait-Until { $d = Get-Delivery $pair $text2; $d -and $d.translation_status -eq 'done' } 20
Write-Check 'letters translated through the queue again' ($sent2.Status -eq 202 -and $done2)
Complete-Drill
