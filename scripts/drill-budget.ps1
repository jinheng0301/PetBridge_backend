# Failure drill: AI daily budget used up (backend TRD 12.2, B8a spec 5.3 item 6).
# The fake provider costs nothing, so the drill writes today's cost counter
# (Redis key ai:cost:YYYYMMDD, in millionths of a dollar) past the budget:
# over 1x polishing stops, over 2x translation stops too. The key is always
# removed at the end.
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\drill.ps1"

$cli = $script:MemuraiCli
$port = Get-DrillRedisPort
$budgetUsd = if ($env:AI_DAILY_BUDGET_USD) { [double]$env:AI_DAILY_BUDGET_USD } else { 5 }
$budget = [int64]($budgetUsd * 1000000)
$key = 'ai:cost:' + (Get-Date).ToUniversalTime().ToString('yyyyMMdd')
$saved = & $cli -p $port get $key

function Set-Cost([int64]$v) { & $cli -p $port set $key $v ex 172800 | Out-Null }

Write-Check 'API ready before' ((Get-ReadyStatus) -eq 'ok')
$pair = New-DrillPair
try {
    Set-Cost ($budget + 1)
    $t1 = "drill budget 1x $([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
    $s1 = Send-Letter $pair $t1 $true
    Wait-Until { $d = Get-Delivery $pair $t1; $d -and $d.translation_status -ne 'pending' -and $d.polish_status -ne 'pending' } 20 | Out-Null
    $d1 = Get-Delivery $pair $t1
    Write-Check 'over budget: translation still works' ($d1.translation_status -eq 'done') "translation_status=$($d1.translation_status)"
    Write-Check 'over budget: polishing is off' ($d1.polish_status -ne 'done') "send $($s1.Status), polish_status=$($d1.polish_status)"

    Set-Cost (2 * $budget + 1)
    $t2 = "drill budget 2x $([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
    $s2 = Send-Letter $pair $t2
    Start-Sleep -Seconds 5
    $d2 = Get-Delivery $pair $t2
    Write-Check 'over 2x budget: letter still delivered' ($s2.Status -eq 202 -and $null -ne $d2) "send $($s2.Status)"
    Write-Check 'over 2x budget: not translated' ($d2.translation_status -ne 'done') "translation_status=$($d2.translation_status)"
} finally {
    if ($saved) { & $cli -p $port set $key $saved ex 172800 | Out-Null } else { & $cli -p $port del $key | Out-Null }
    Write-Host "restored $key"
}

$t3 = "drill budget after $([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
Send-Letter $pair $t3 | Out-Null
$ok = Wait-Until { $d = Get-Delivery $pair $t3; $d -and $d.translation_status -eq 'done' } 20
Write-Check 'translation back after the counter is cleared' $ok
Complete-Drill
