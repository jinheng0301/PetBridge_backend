# Shared helpers for the backup, restore and drill scripts (B8a spec 5.3, 5.4).
# Dot-source it: . "$PSScriptRoot\lib\pg.ps1"

# Databases no drill or restore may write to.
$script:ProtectedDatabases = @('petbridge', 'petbridge_test')

function Get-PgBin {
    $dir = $env:PG_BIN
    if (-not $dir) { $dir = 'C:\Program Files\PostgreSQL\16\bin' }
    if (-not (Test-Path (Join-Path $dir 'pg_dump.exe'))) {
        throw "pg_dump.exe not found in $dir (set PG_BIN to the PostgreSQL bin folder)"
    }
    return $dir
}

# Get-PgConn parses DATABASE_URL (or the URL given) into its parts.
function Get-PgConn([string]$Url = $env:DATABASE_URL) {
    if (-not $Url) { throw 'DATABASE_URL is not set (run through task, which loads .env)' }
    $u = [Uri]$Url
    $user, $pass = $u.UserInfo.Split(':', 2)
    $port = $u.Port
    if ($port -lt 0) { $port = 5432 }
    return @{
        Host     = $u.Host
        Port     = $port
        User     = [Uri]::UnescapeDataString($user)
        Password = if ($pass) { [Uri]::UnescapeDataString($pass) } else { '' }
        Database = $u.AbsolutePath.TrimStart('/')
    }
}

# Use-PgPassword puts the password where the PostgreSQL tools read it, never on a command line.
function Use-PgPassword($conn) {
    $env:PGPASSWORD = $conn.Password
}

function Assert-WritableTarget([string]$Database) {
    if ($script:ProtectedDatabases -contains $Database.ToLowerInvariant()) {
        throw "refusing to write to database '$Database': it is protected (drills use their own databases)"
    }
}

# Invoke-Pg runs a PostgreSQL tool and throws when it fails.
function Invoke-Pg([string]$Tool, [string[]]$Arguments) {
    $exe = Join-Path (Get-PgBin) "$Tool.exe"
    & $exe @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Tool failed with exit code $LASTEXITCODE" }
}

# Invoke-PgScalar runs one query and returns its rows as text.
function Invoke-PgScalar($conn, [string]$Database, [string]$Sql) {
    $exe = Join-Path (Get-PgBin) 'psql.exe'
    $out = & $exe -h $conn.Host -p $conn.Port -U $conn.User -d $Database -tA -v ON_ERROR_STOP=1 -c $Sql
    if ($LASTEXITCODE -ne 0) { throw "psql failed on $Database" }
    return $out
}

# Reset-Database drops and recreates a drill database owned by the connecting role.
function Reset-Database($conn, [string]$Database) {
    Assert-WritableTarget $Database
    Invoke-Pg 'dropdb' @('-h', $conn.Host, '-p', $conn.Port, '-U', $conn.User, '--if-exists', $Database)
    Invoke-Pg 'createdb' @('-h', $conn.Host, '-p', $conn.Port, '-U', $conn.User, '-O', $conn.User, $Database)
}
