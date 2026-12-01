# Restore drill (B8a spec 5.4): restores a backup into a fresh database and
# checks it against the database it came from: migration version and the row
# count of every table. Exits 1 on any difference.
# Usage: task restore-drill                 (newest dump in backups/)
#        task restore-drill -- -Dump backups\petbridge-....dump
# Compare right after the backup: rows written in between show up as DIFF.
param(
    [string]$Dump = '',
    [string]$Target = 'petbridge_restore',
    [string]$Source = '',
    [string]$BackupDir = 'backups'
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\lib\pg.ps1"

Assert-WritableTarget $Target
$conn = Get-PgConn
if (-not $Source) { $Source = $conn.Database }
Use-PgPassword $conn

if (-not $Dump) {
    $latest = Get-ChildItem $BackupDir -Filter "$Source-*.dump" -ErrorAction SilentlyContinue |
        Sort-Object Name -Descending | Select-Object -First 1
    if (-not $latest) { throw "no backup of $Source in $BackupDir (run: task backup)" }
    $Dump = $latest.FullName
}
Write-Host "restore    $Dump -> $Target"

Reset-Database $conn $Target
$sw = [Diagnostics.Stopwatch]::StartNew()
Invoke-Pg 'pg_restore' @('-h', $conn.Host, '-p', $conn.Port, '-U', $conn.User, '--no-owner', '-d', $Target, $Dump)
$sw.Stop()

$failed = $false
$versionSql = 'select coalesce(max(version_id), 0) from goose_db_version where is_applied'
$srcVer = Invoke-PgScalar $conn $Source $versionSql
$dstVer = Invoke-PgScalar $conn $Target $versionSql
if ($srcVer -eq $dstVer) { Write-Host "VERSION ok ($dstVer)" } else { Write-Host "VERSION mismatch (source $srcVer, restored $dstVer)"; $failed = $true }

$tables = Invoke-PgScalar $conn $Source "select tablename from pg_tables where schemaname = 'public' order by tablename"
foreach ($t in $tables) {
    if (-not $t) { continue }
    $sql = "select count(*) from public.""$t"""
    $src = Invoke-PgScalar $conn $Source $sql
    $dst = Invoke-PgScalar $conn $Target $sql
    $mark = if ($src -eq $dst) { 'ok' } else { $failed = $true; 'DIFF' }
    Write-Host ("{0,-22} {1,10} {2,10} {3}" -f $t, $src, $dst, $mark)
}

Write-Host ("restore_seconds {0:N2}" -f $sw.Elapsed.TotalSeconds)
Write-Host ("size_mb    {0:N2}" -f ((Get-Item $Dump).Length / 1MB))
if ($failed) { Write-Host 'RESTORE DRILL FAILED'; exit 1 }
Write-Host 'RESTORE DRILL OK'
