# Backs up one database with pg_dump (custom format) into backups/, keeping the
# newest -Keep files of that database (B8a spec 5.4). Redis is not backed up:
# it only holds rate-limit counters, caches, presence and the queue.
# Usage: task backup -- -Database petbridge -Keep 7
param(
    [string]$Database = '',
    [int]$Keep = 7,
    [string]$OutDir = 'backups'
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\pg.ps1"

$conn = Get-PgConn
if (-not $Database) { $Database = $conn.Database }
if ($Keep -lt 1) { throw '-Keep must be at least 1' }
Use-PgPassword $conn
New-Item -ItemType Directory -Force $OutDir | Out-Null

$stamp = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ')
$file = Join-Path $OutDir "$Database-$stamp.dump"
$sw = [Diagnostics.Stopwatch]::StartNew()
Invoke-Pg 'pg_dump' @('-h', $conn.Host, '-p', $conn.Port, '-U', $conn.User, '-Fc', '-f', $file, $Database)
$sw.Stop()

$size = (Get-Item $file).Length / 1MB
Write-Host ("backup     {0}" -f $file)
Write-Host ("backup_seconds {0:N2}" -f $sw.Elapsed.TotalSeconds)
Write-Host ("size_mb    {0:N2}" -f $size)

# Only this database's dumps count toward -Keep.
Get-ChildItem $OutDir -Filter "$Database-*.dump" | Sort-Object Name -Descending |
    Select-Object -Skip $Keep | ForEach-Object {
        Remove-Item $_.FullName
        Write-Host "removed    $($_.Name)"
    }
