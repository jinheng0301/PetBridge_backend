# Helpers for the failure drills (B8a spec 5.3). Dot-source after lib\pg.ps1.
# The API under test must run against petbridge_drill with dev login on.
Add-Type -AssemblyName System.Net.Http
$script:Http = New-Object System.Net.Http.HttpClient
$script:Http.Timeout = [TimeSpan]::FromSeconds(20)
$script:Results = New-Object System.Collections.ArrayList

function Get-ApiBase {
    $port = $env:APP_PORT
    if (-not $port) { $port = '8090' }
    return "http://localhost:$port"
}

# Invoke-Api returns @{ Status; Json; Seconds }; Status 0 means no answer.
function Invoke-Api([string]$Method, [string]$Path, [string]$Token = '', $Body = $null) {
    $req = New-Object System.Net.Http.HttpRequestMessage ([System.Net.Http.HttpMethod]::new($Method)), ((Get-ApiBase) + $Path)
    if ($Token) { $req.Headers.Authorization = New-Object System.Net.Http.Headers.AuthenticationHeaderValue 'Bearer', $Token }
    if ($null -ne $Body) {
        $req.Content = New-Object System.Net.Http.StringContent (($Body | ConvertTo-Json -Depth 6 -Compress), [Text.Encoding]::UTF8, 'application/json')
    }
    $sw = [Diagnostics.Stopwatch]::StartNew()
    try {
        $res = $script:Http.SendAsync($req).GetAwaiter().GetResult()
        $text = $res.Content.ReadAsStringAsync().GetAwaiter().GetResult()
        $json = $null
        try { $json = $text | ConvertFrom-Json } catch { }
        return @{ Status = [int]$res.StatusCode; Json = $json; Seconds = $sw.Elapsed.TotalSeconds }
    } catch {
        return @{ Status = 0; Json = $null; Seconds = $sw.Elapsed.TotalSeconds }
    }
}

function Write-Check([string]$Name, [bool]$Ok, [string]$Detail = '') {
    $mark = if ($Ok) { 'PASS' } else { 'FAIL' }
    Write-Host ("{0}  {1}  {2}" -f $mark, $Name, $Detail)
    [void]$script:Results.Add($Ok)
}

function Complete-Drill {
    $failed = ($script:Results | Where-Object { -not $_ }).Count
    if ($failed -gt 0) { Write-Host "DRILL FAILED ($failed checks)"; exit 1 }
    Write-Host 'DRILL OK'
}

# Wait-Until polls $Test (a scriptblock returning bool) until it is true or $Seconds pass.
function Wait-Until([scriptblock]$Test, [int]$Seconds) {
    $deadline = (Get-Date).AddSeconds($Seconds)
    while ((Get-Date) -lt $deadline) {
        if (& $Test) { return $true }
        Start-Sleep -Milliseconds 500
    }
    return $false
}

function Get-ReadyStatus {
    $r = Invoke-Api 'GET' '/readyz'
    if ($r.Status -ne 200 -or -not $r.Json) { return "http $($r.Status)" }
    return $r.Json.data.status
}

# New-DrillPair signs up two adults; the second joins the first one's room.
function New-DrillPair {
    $stamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
    $pair = @{}
    foreach ($who in 'x', 'y') {
        $login = Invoke-Api 'POST' '/api/v1/auth/login/dev' '' @{ email = "drill-$who-$stamp@local" }
        if ($login.Status -ne 200) { throw "dev login failed ($($login.Status)); is DEV_LOGIN_ENABLED=true?" }
        $tok = $login.Json.data.access_token
        $lang = if ($who -eq 'x') { 'ja' } else { 'ko' }
        $ob = Invoke-Api 'POST' '/api/v1/me/onboarding' $tok @{ native_lang = $lang; mbti = 'ENFP'; nickname = "drill$who"; age_band = '18_plus'; tz = 'Asia/Tokyo' }
        if ($ob.Status -ne 200) { throw "onboarding failed ($($ob.Status))" }
        $pair[$who] = @{ Token = $tok; Id = $ob.Json.data.user.id; Room = $ob.Json.data.room.id; Code = $ob.Json.data.invite_code.code }
    }
    $join = Invoke-Api 'POST' '/api/v1/rooms/join' $pair.y.Token @{ code = $pair.x.Code }
    if ($join.Status -ne 200) { throw "join failed ($($join.Status))" }
    return $pair
}

# Send-Letter sends a direct letter from x to y in x's room and returns the response.
function Send-Letter($Pair, [string]$Text, [bool]$Polish = $false) {
    return Invoke-Api 'POST' "/api/v1/rooms/$($Pair.x.Room)/messages" $Pair.x.Token @{
        client_msg_id = [guid]::NewGuid().ToString(); kind = 'text'; scope = 'dm'; to_user_id = $Pair.y.Id; text = $Text; polish = $Polish
    }
}

# Get-Delivery returns y's copy of the message whose text is $Text, or $null.
function Get-Delivery($Pair, [string]$Text) {
    $r = Invoke-Api 'GET' "/api/v1/rooms/$($Pair.x.Room)/messages?limit=50" $Pair.y.Token
    if ($r.Status -ne 200) { return $null }
    foreach ($m in $r.Json.data.items) {
        if ($m.text -eq $Text) { return $m.delivery }
    }
    return $null
}

# The drills stop and write to Redis, so they run against their own Memurai
# (default port 6380), never the 6379 one the everyday dev servers share.
$script:MemuraiDir = if ($env:MEMURAI_DIR) { $env:MEMURAI_DIR } else { 'C:\Users\user\tools\memurai' }
$script:MemuraiCli = Join-Path $script:MemuraiDir 'Memurai\memurai-cli.exe'

function Get-DrillRedisPort {
    $url = $env:REDIS_URL
    if (-not $url) { throw 'REDIS_URL is not set' }
    $port = ([Uri]$url).Port
    if ($port -le 0) { $port = 6379 }
    if ($port -eq 6379) {
        throw 'refusing to drill on Redis port 6379: the everyday dev servers use it. Start a drill Memurai (see runbook 3) and set REDIS_URL=redis://127.0.0.1:6380/0'
    }
    return $port
}

function Stop-DrillRedis([int]$Port) {
    $owner = (Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1).OwningProcess
    if (-not $owner) { return }
    $p = Get-Process -Id $owner -ErrorAction SilentlyContinue
    if ($p -and $p.ProcessName -eq 'memurai') { Stop-Process -Id $owner -Force }
    else { throw "port $Port is held by $($p.ProcessName), not memurai; not stopping it" }
}

function Start-DrillRedis([int]$Port) {
    $data = Join-Path $script:MemuraiDir "data-$Port"
    New-Item -ItemType Directory -Force $data | Out-Null
    Start-Process -WindowStyle Hidden -FilePath (Join-Path $script:MemuraiDir 'Memurai\memurai.exe') -ArgumentList @(
        '--port', "$Port", '--bind', '127.0.0.1', '--save', '""', '--appendonly', 'no', '--dir', $data)
    for ($i = 0; $i -lt 20; $i++) {
        Start-Sleep -Milliseconds 500
        if ((& $script:MemuraiCli -p $Port ping 2>$null) -eq 'PONG') { return }
    }
    throw "Memurai on port $Port did not start"
}

# Assert-DrillTarget refuses to run unless this shell points at the drill
# setup: DATABASE_URL names petbridge_drill and APP_PORT is set to something
# other than the everyday 8090. The API and worker must be started from this
# same shell (runbook 3), so these are the values they use too.
function Assert-DrillTarget {
    . "$PSScriptRoot\pg.ps1"
    $db = (Get-PgConn).Database
    if ($db -ne 'petbridge_drill') {
        throw "refusing to drill: DATABASE_URL names '$db', drills only run on petbridge_drill (runbook 3)"
    }
    if (-not $env:APP_PORT -or $env:APP_PORT -eq '8090') {
        throw 'refusing to drill: set APP_PORT to the drill API port (not 8090, the everyday dev API) in this shell (runbook 3)'
    }
}
Assert-DrillTarget
