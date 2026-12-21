[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $PostgresBin,
    [Parameter(Mandatory)] [string] $GoosePath,
    [Parameter(Mandatory)] [string] $AgeBin,
    [Parameter(Mandatory)] [string] $BashPath,
    [string] $PrimaryScratchRoot,
    [string] $RecoveryCopyRoot
)

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$fixtures = Join-Path $PSScriptRoot 'postgres'
$audit = Join-Path $repo 'backend/db/reference/003_integrity_audit.sql'
$backupScript = Join-Path $repo 'infra/scripts/backup-dev.sh'
$PostgresBin = (Resolve-Path -LiteralPath $PostgresBin).Path
$GoosePath = (Resolve-Path -LiteralPath $GoosePath).Path
$AgeBin = (Resolve-Path -LiteralPath $AgeBin).Path
$BashPath = (Resolve-Path -LiteralPath $BashPath).Path
$suffix = if ($IsWindows) { '.exe' } else { '' }
$database = 'pvo_recovery_drill'
$sourceAdmin = 'pvo_drill_source_admin'
$targetAdmin = 'pvo_drill_target_admin'
$migrator = 'pvo_check_migrator'
$runtime = 'pvo_check_runtime'
$backup = 'pvo_check_backup'
$quarantine = 'pvo_check_quarantine'
$roles = @($sourceAdmin, $targetAdmin, $migrator, $runtime, $backup, $quarantine)
$passwords = @{}
foreach ($role in $roles) { $passwords[$role] = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32)) }

function Run-Native([string] $Executable, [string[]] $Arguments) {
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Executable exited with code $LASTEXITCODE." }
}

function Psql([string[]] $Arguments) {
    Run-Native (Join-Path $PostgresBin "psql$suffix") (@('-X', '-qAt', '--no-password', '-v', 'ON_ERROR_STOP=1') + $Arguments)
}

function Run-Bash([string] $Command) {
    Run-Native $BashPath @('--noprofile', '--norc', '-c', "set -euo pipefail; $Command")
}

function Require-Output($Actual, [string] $Expected, [string] $Description) {
    if (($Actual -join "`n") -cne $Expected) { throw "Unexpected result: $Description" }
}

function Check-Denied([string] $Statement) {
    $result = & (Join-Path $PostgresBin "psql$suffix") -X -qAt --no-password -v ON_ERROR_STOP=1 -v VERBOSITY=verbose -c $Statement 2>&1
    if ($LASTEXITCODE -eq 0 -or ($result -join "`n") -notmatch '\b42501\b') {
        throw "Expected permission denial for role ${env:PGUSER}: $Statement"
    }
}

function Use-Database([int] $Port, [string] $Role, [string] $Name) {
    $env:PGPORT = [string] $Port
    $env:PGUSER = $Role
    $env:PGPASSWORD = $passwords[$Role]
    $env:PGDATABASE = $Name
}

function New-LoopbackPort {
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
    $listener.Start()
    try { $listener.LocalEndpoint.Port } finally { $listener.Stop() }
}

function Start-Cluster([string] $DataDir, [int] $Port, [string] $Admin) {
    $passwordFile = "$DataDir.init-password"
    try {
        Set-Content -LiteralPath $passwordFile -Value $passwords[$Admin] -Encoding ascii
        Run-Native (Join-Path $PostgresBin "initdb$suffix") @('-D', $DataDir, '-U', $Admin, '--auth=scram-sha-256',
            "--pwfile=$passwordFile", '--encoding=UTF8', '--locale=C') | Out-Null
    } finally {
        Remove-Item -LiteralPath $passwordFile -ErrorAction SilentlyContinue
    }
    Run-Native (Join-Path $PostgresBin "pg_ctl$suffix") @('-D', $DataDir, '-l', "$DataDir.log",
        '-o', "-h 127.0.0.1 -p $Port", '-w', 'start')
}

function Stop-Cluster([string] $DataDir) {
    if (Test-Path -LiteralPath (Join-Path $DataDir 'postmaster.pid')) {
        Run-Native (Join-Path $PostgresBin "pg_ctl$suffix") @('-D', $DataDir, '-m', 'fast', '-w', 'stop')
    }
}

function Remove-DrillWorkspace([string] $Directory, [string] $Root, [string] $Prefix) {
    $resolved = (Resolve-Path -LiteralPath $Directory).Path
    if ((Split-Path -Parent $resolved) -ne $Root -or (Split-Path -Leaf $resolved) -notlike "$Prefix-*") {
        throw 'Refusing to remove a path outside the recovery drill directory.'
    }
    Remove-Item -LiteralPath $resolved -Recurse
}

function Assert-RecoveryCopy([string] $Directory, $ExpectedManifest) {
    $restoredManifest = Get-Content -LiteralPath (Join-Path $Directory 'manifest.json') -Raw | ConvertFrom-Json
    if ($restoredManifest.format -ne 1 -or $restoredManifest.migration -ne 5 -or $restoredManifest.rolePasswordsIncluded) {
        throw 'Unexpected copied manifest metadata.'
    }
    foreach ($entry in $ExpectedManifest.files) {
        $matching = @($restoredManifest.files | Where-Object { $_.name -ceq $entry.name })
        if ($matching.Count -ne 1 -or $matching[0].sha256 -cne $entry.sha256) { throw 'Copied manifest differs from staged manifest.' }
        $path = Join-Path $Directory $entry.name
        if (!(Test-Path -LiteralPath $path -PathType Leaf)) { throw 'Encrypted copy is missing a required artifact.' }
        $artifact = Get-Item -LiteralPath $path
        if ($artifact.Length -eq 0 -or $artifact.Length -ne $matching[0].bytes -or
            (Get-FileHash -LiteralPath $artifact.FullName -Algorithm SHA256).Hash -cne $matching[0].sha256) {
            throw 'Encrypted copy failed manifest verification.'
        }
    }
}

function Require-RecoveryRejection([scriptblock] $Verify, [string] $Expected) {
    try {
        & $Verify
    } catch {
        if ($_.Exception.Message -ceq $Expected) { return }
        throw
    }
    throw "Recovery verification accepted a fixture expected to fail: $Expected"
}

function Snapshot([string] $Schema) {
    (Psql @('-v', "fixture_schema=$Schema", '-v', 'full_snapshot=true', '-f', (Join-Path $fixtures 'snapshot.sql'))) -join "`n"
}

$envNames = @('PATH', 'PGHOST', 'PGHOSTADDR', 'PGPORT', 'PGDATABASE', 'PGUSER', 'PGPASSWORD',
    'PGSERVICE', 'PGSERVICEFILE', 'PGOPTIONS', 'PGSSLMODE', 'PGCLIENTENCODING', 'PGTZ', 'GOOSE_DRIVER',
    'GOOSE_DBSTRING', 'PVO_BACKUP_DATABASE_URL', 'PVO_BACKUP_DIR', 'PVO_AGE_RECIPIENT', 'PVO_DRILL_ROLE_ARCHIVE',
    'PVO_DRILL_ARCHIVE', 'PVO_DRILL_CHECKSUM', 'PVO_DRILL_KEY', 'PVO_DRILL_WRONG_KEY')
$priorEnv = @{}
foreach ($name in $envNames) { $priorEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }

$tempRoot = [IO.Path]::TrimEndingDirectorySeparator((Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).Path)
$scratch = Join-Path $tempRoot ('pvo-restore-drill-' + [Guid]::NewGuid().ToString('N'))
$primaryRoot = $null
$primaryScratch = $scratch
if ($PSBoundParameters.ContainsKey('PrimaryScratchRoot')) {
    $primaryDirectory = Get-Item -LiteralPath $PrimaryScratchRoot
    if ($primaryDirectory.PSProvider.Name -ne 'FileSystem' -or !$primaryDirectory.PSIsContainer) {
        throw 'PrimaryScratchRoot must be an existing filesystem directory.'
    }
    $primaryRoot = [IO.Path]::TrimEndingDirectorySeparator($primaryDirectory.FullName)
    $primaryScratch = Join-Path $primaryRoot ('pvo-restore-primary-' + [Guid]::NewGuid().ToString('N'))
}
$sourceData = Join-Path $primaryScratch 'source-db'
$targetData = Join-Path $scratch 'target-db'
$staging = Join-Path $primaryScratch 'backup-staging'
$copy = Join-Path $scratch 'recovery-copy'
$recoveryRoot = $null
$storedCopy = $copy
if ($PSBoundParameters.ContainsKey('RecoveryCopyRoot')) {
    $directory = Get-Item -LiteralPath $RecoveryCopyRoot
    if ($directory.PSProvider.Name -ne 'FileSystem' -or !$directory.PSIsContainer) {
        throw 'RecoveryCopyRoot must be an existing filesystem directory.'
    }
    $recoveryRoot = [IO.Path]::TrimEndingDirectorySeparator($directory.FullName)
    $storedCopy = Join-Path $recoveryRoot ('pvo-restore-copy-' + [Guid]::NewGuid().ToString('N'))
}
$keyDir = Join-Path $scratch 'keys'
$key = Join-Path $keyDir 'recovery.agekey'
$wrongKey = Join-Path $keyDir 'wrong.agekey'
$passed = $false
$separateCopyCreated = $false
$artifactNames = @()

try {
    if ($primaryRoot) { New-Item -ItemType Directory -Path $primaryScratch | Out-Null }
    New-Item -ItemType Directory -Path $scratch, $staging, $copy, $keyDir | Out-Null
    if ($recoveryRoot) {
        New-Item -ItemType Directory -Path $storedCopy | Out-Null
        $separateCopyCreated = $true
    }
    if ($IsWindows) {
        $acl = Get-Acl -LiteralPath $keyDir
        $acl.SetAccessRuleProtection($true, $false)
        $identity = [Security.Principal.WindowsIdentity]::GetCurrent().User
        $rule = [Security.AccessControl.FileSystemAccessRule]::new($identity, 'FullControl',
            'ContainerInherit,ObjectInherit', 'None', 'Allow')
        $acl.SetAccessRule($rule)
        Set-Acl -LiteralPath $keyDir -AclObject $acl
    } else {
        Run-Native chmod @('700', $keyDir)
    }
    $pgVersion = Run-Native (Join-Path $PostgresBin "postgres$suffix") @('--version')
    if ($pgVersion -notmatch '\b18(?:\.|$)') { throw "Expected PostgreSQL 18, got $pgVersion." }
    $pgVersion
    $gooseVersion = Run-Native $GoosePath @('-version')
    $ageVersion = Run-Native (Join-Path $AgeBin "age$suffix") @('--version')
    $gooseVersion
    "age $ageVersion"

    foreach ($name in ($envNames | Where-Object { $_ -ne 'PATH' })) {
        Remove-Item -LiteralPath "Env:$name" -ErrorAction SilentlyContinue
    }
    $env:PATH = @($PostgresBin, $AgeBin, $priorEnv['PATH']) -join [IO.Path]::PathSeparator
    $env:PGHOST = '127.0.0.1'
    $env:PGSSLMODE = 'disable'
    $env:PGCLIENTENCODING = 'UTF8'
    $env:PGTZ = 'UTC'
    $sourcePort = New-LoopbackPort
    Start-Cluster $sourceData $sourcePort $sourceAdmin
    $targetPort = New-LoopbackPort
    Use-Database $sourcePort $sourceAdmin 'postgres'
    # Deliver generated fixture passwords on stdin, outside child command arguments.
    $roleSql = foreach ($role in @($migrator, $runtime, $backup)) {
        "CREATE ROLE $role LOGIN PASSWORD '$($passwords[$role])';"
    }
    $roleSql += "CREATE ROLE $quarantine NOLOGIN;"
    $roleSql += "CREATE DATABASE $database OWNER $migrator;"
    $roleSql | & (Join-Path $PostgresBin "psql$suffix") -X -q --no-password -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) { throw 'Failed to create the source drill database and roles.' }

    Use-Database $sourcePort $migrator $database
    $env:GOOSE_DRIVER = 'postgres'
    $env:GOOSE_DBSTRING = "postgres://$migrator@127.0.0.1:$sourcePort/$database`?sslmode=disable"
    Run-Native $GoosePath @('-dir', (Join-Path $repo 'backend/db/migrations'), '-table', 'public.goose_db_version', 'up')
    foreach ($fixture in @('domain-fixture.sql', 'operations-fixture.sql', 'recovery-fixture.sql',
        'candidate-grants.sql', 'quarantine-grants.sql')) {
        Psql @('-f', (Join-Path $fixtures $fixture))
    }
    Require-Output (Psql @('-f', $audit)) '' 'source reference audit'

    $roleSummary = @'
SELECT rolname, rolcanlogin, rolsuper, rolcreaterole, rolcreatedb, rolreplication, rolbypassrls
FROM pg_roles WHERE rolname IN ('pvo_check_migrator', 'pvo_check_runtime', 'pvo_check_backup',
    'pvo_check_quarantine') ORDER BY rolname;
'@
    $ledgerQuery = 'SELECT version_id, is_applied FROM public.goose_db_version ORDER BY id;'
    $catalogQuery = @'
SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = 'pvo'),
       (SELECT count(*) FROM pg_views WHERE schemaname = 'pvo'),
       (SELECT count(*) FROM pg_tables WHERE schemaname = 'pvo_ops'),
       (SELECT string_agg(code, ',' ORDER BY code) FROM pvo.language),
       (SELECT count(*) FROM pg_namespace WHERE nspname IN ('pvo', 'pvo_ops') AND nspowner = 'pvo_check_migrator'::regrole),
       (SELECT extversion FROM pg_extension WHERE extname = 'pg_trgm');
'@
    $sourceCatalog = (Psql @('-c', $catalogQuery)) -join "`n"
    $sourceDomain = Snapshot 'pvo'
    $sourceOps = Snapshot 'pvo_ops'
    $sourceLedger = (Psql @('-c', $ledgerQuery)) -join "`n"
    $sourceRoles = (Psql @('-c', $roleSummary)) -join "`n"
    $schemaVersion = Psql @('-c', 'SELECT max(version_id) FROM public.goose_db_version WHERE is_applied;')
    Require-Output $schemaVersion '5' 'source migration version'
    $priorEpoch = Psql @('-c', 'SELECT extract(epoch FROM restore_epoch)::bigint FROM pvo_ops.owner_account;')
    $activeSessions = @'
SELECT count(*) FROM pvo_ops.session s JOIN pvo_ops.owner_account a ON a.id = s.owner_id
WHERE a.enabled AND a.credential_version = s.credential_version AND s.revoked_at IS NULL
  AND s.expires_at > clock_timestamp() AND s.last_seen_at + interval '24 hours' > clock_timestamp();
'@
    Require-Output (Psql @('-c', $activeSessions)) '1' 'active synthetic session before backup'

    $keygen = Join-Path $AgeBin "age-keygen$suffix"
    foreach ($identityFile in @($key, $wrongKey)) {
        & $keygen 2> "$identityFile.public.log" | Set-Content -LiteralPath $identityFile -Encoding ascii
        if ($LASTEXITCODE -ne 0) { throw 'Failed to generate a disposable recovery key.' }
    }
    $env:PVO_AGE_RECIPIENT = Run-Native $keygen @('-y', $key)
    $env:PVO_BACKUP_DIR = $staging
    $env:PVO_BACKUP_DATABASE_URL = "postgres://$backup@127.0.0.1:$sourcePort/$database`?sslmode=disable"
    # Let Bash own these pipelines so PowerShell never interprets the binary archive as text.
    Use-Database $sourcePort $backup $database
    $backupStartedAt = [DateTimeOffset]::UtcNow
    Run-Native $BashPath @('--noprofile', '--norc', ($backupScript -replace '\\', '/'))
    $archive = Get-ChildItem -LiteralPath $staging -File -Filter '*.dump.age'
    if (@($archive).Count -ne 1) { throw 'Expected one encrypted database archive.' }
    $checksum = $archive.Name + '.sha256'
    $env:PVO_DRILL_ROLE_ARCHIVE = Join-Path $staging 'roles.sql.age'
    Use-Database $sourcePort $sourceAdmin 'postgres'
    Run-Bash 'pg_dumpall --roles-only --no-role-passwords --no-password | age -r "$PVO_AGE_RECIPIENT" > "$PVO_DRILL_ROLE_ARCHIVE"'

    $manifest = [ordered]@{
        format = 1; database = $database; postgresql = $pgVersion; migration = [int] $schemaVersion
        backupStartedUtc = $backupStartedAt.ToString('o'); rolePasswordsIncluded = $false
        files = @($archive.Name, 'roles.sql.age' | ForEach-Object {
            $artifact = Get-Item -LiteralPath (Join-Path $staging $_)
            [ordered]@{ name = $_; bytes = $artifact.Length; sha256 = (Get-FileHash -LiteralPath $artifact.FullName -Algorithm SHA256).Hash }
        })
    }
    $manifest | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath (Join-Path $staging 'manifest.json') -Encoding utf8
    $artifactNames = @($archive.Name, $checksum, 'roles.sql.age', 'manifest.json')
    foreach ($name in $artifactNames) {
        Copy-Item -LiteralPath (Join-Path $staging $name) -Destination $storedCopy
    }
    foreach ($name in $artifactNames) {
        Remove-Item -LiteralPath (Join-Path $staging $name)
    }
    'Encrypted database and role archives copied with a manifest. The staging copies were removed.'

    Use-Database $sourcePort $migrator $database
    Psql @('-c', "INSERT INTO pvo.change_set VALUES ('20000000-0000-4000-8000-000000000099', 'post_backup_marker', clock_timestamp());")
    $outageAt = [DateTimeOffset]::UtcNow
    $recoveryTimer = [Diagnostics.Stopwatch]::StartNew()
    Stop-Cluster $sourceData
    if ($separateCopyCreated) {
        foreach ($name in $artifactNames) {
            Copy-Item -LiteralPath (Join-Path $storedCopy $name) -Destination $copy
        }
        'Encrypted artifacts retrieved from the selected recovery directory with the source offline.'
    }

    # Simulate a failed copy and damaged ciphertext without changing the good copy.
    $probe = Join-Path $scratch 'rejected-recovery-copy'
    New-Item -ItemType Directory -Path $probe | Out-Null
    foreach ($name in @($archive.Name, $checksum, 'manifest.json')) {
        Copy-Item -LiteralPath (Join-Path $copy $name) -Destination $probe
    }
    Require-RecoveryRejection { Assert-RecoveryCopy $probe $manifest } 'Encrypted copy is missing a required artifact.'
    Copy-Item -LiteralPath (Join-Path $copy 'roles.sql.age') -Destination $probe

    $damaged = Join-Path $probe $archive.Name
    $ciphertext = [IO.File]::Open($damaged, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite)
    try {
        $last = $ciphertext.Seek(-1, [IO.SeekOrigin]::End)
        $byte = $ciphertext.ReadByte()
        $ciphertext.Position = $last
        $ciphertext.WriteByte([byte]($byte -bxor 1))
    } finally {
        $ciphertext.Dispose()
    }
    Require-RecoveryRejection { Assert-RecoveryCopy $probe $manifest } 'Encrypted copy failed manifest verification.'
    $env:PVO_DRILL_ARCHIVE = $damaged
    $env:PVO_DRILL_KEY = $key
    Run-Bash 'if age --decrypt -i "$PVO_DRILL_KEY" "$PVO_DRILL_ARCHIVE" >/dev/null 2>&1; then echo "Damaged ciphertext unexpectedly decrypted." >&2; exit 1; fi'
    Require-Output (Test-Path -LiteralPath $targetData) 'False' 'restore target untouched by rejected copies'
    'Missing role archive and damaged ciphertext were rejected before restore.'

    Assert-RecoveryCopy $copy $manifest
    $env:PVO_BACKUP_DIR = $copy
    $env:PVO_DRILL_CHECKSUM = $checksum
    $env:PVO_DRILL_ARCHIVE = Join-Path $copy $archive.Name
    $env:PVO_DRILL_ROLE_ARCHIVE = Join-Path $copy 'roles.sql.age'
    $env:PVO_DRILL_KEY = $key
    $env:PVO_DRILL_WRONG_KEY = $wrongKey
    Run-Bash 'cd "$PVO_BACKUP_DIR"; sha256sum --check -- "$PVO_DRILL_CHECKSUM"'
    Run-Bash 'if age --decrypt -i "$PVO_DRILL_WRONG_KEY" "$PVO_DRILL_ARCHIVE" >/dev/null 2>&1; then echo "Wrong key unexpectedly decrypted the archive." >&2; exit 1; fi'
    # Authenticate both streams fully before opening a privileged restore connection.
    Run-Bash 'age --decrypt -i "$PVO_DRILL_KEY" "$PVO_DRILL_ARCHIVE" >/dev/null; age --decrypt -i "$PVO_DRILL_KEY" "$PVO_DRILL_ROLE_ARCHIVE" >/dev/null'
    'Copied checksums and age authentication passed; the unrelated key was rejected. The source is offline.'

    Start-Cluster $targetData $targetPort $targetAdmin
    Use-Database $targetPort $targetAdmin 'postgres'
    Run-Bash 'age --decrypt -i "$PVO_DRILL_KEY" "$PVO_DRILL_ROLE_ARCHIVE" | psql -X -q --no-password -v ON_ERROR_STOP=1 --single-transaction --file=-'
    Require-Output (Psql @('-c', $roleSummary)) $sourceRoles 'restored application role attributes'
    Require-Output (Psql @('-c', "SELECT count(*) FROM pg_authid WHERE rolname IN ('$migrator', '$runtime', '$backup', '$quarantine') AND rolpassword IS NOT NULL;")) `
        '0' 'restored roles have no copied database password verifiers'
    Psql @('-c', "CREATE DATABASE $database OWNER $migrator TEMPLATE template0;")
    Use-Database $targetPort $targetAdmin $database
    Run-Bash 'age --decrypt -i "$PVO_DRILL_KEY" "$PVO_DRILL_ARCHIVE" | pg_restore --no-password --exit-on-error --single-transaction --dbname="$PGDATABASE"'

    Require-Output (Psql @('-c', $catalogQuery)) $sourceCatalog 'restored catalog and schema ownership'
    Require-Output (Psql @('-c', $ledgerQuery)) $sourceLedger 'restored migration ledger'
    Require-Output (Snapshot 'pvo') $sourceDomain 'restored domain rows and lineage'
    Require-Output (Snapshot 'pvo_ops') $sourceOps 'restored operational rows before quarantine'
    Require-Output (Psql @('-f', $audit)) '' 'restored reference integrity audit'
    Require-Output (Psql @('-c', "SELECT count(*) FROM pvo.change_set WHERE operation_kind = 'post_backup_marker';")) `
        '0' 'post-backup write absent at recovery point'
    Require-Output (Psql @('-c', @'
SELECT has_table_privilege('pvo_check_runtime', 'pvo.language', 'SELECT'),
       has_table_privilege('pvo_check_runtime', 'pvo.knowledge_item', 'INSERT'),
       has_column_privilege('pvo_check_runtime', 'pvo_ops.operation_receipt', 'outcome', 'SELECT'),
       has_column_privilege('pvo_check_runtime', 'pvo_ops.operation_receipt', 'request_verifier', 'SELECT'),
       has_table_privilege('pvo_check_backup', 'pvo_ops.session', 'SELECT'),
       has_table_privilege('pvo_check_backup', 'pvo_ops.session', 'DELETE'),
       has_sequence_privilege('pvo_check_backup', 'public.goose_db_version_id_seq', 'SELECT');
'@)) 't|f|t|f|t|f|t' 'restored runtime and backup ACLs'
    'Restored snapshot, role metadata, migration ledger and integrity audit matched the source backup.'

    Require-Output (Psql @('-c', $activeSessions)) '1' 'copied session still active before offline quarantine'
    # Enable only on the isolated target, with a fresh credential delivered on stdin.
    "ALTER ROLE $quarantine LOGIN PASSWORD '$($passwords[$quarantine])';" |
        & (Join-Path $PostgresBin "psql$suffix") -X -q --no-password -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) { throw 'Failed to enable the disposable quarantine login.' }
    try {
        Use-Database $targetPort $quarantine $database
        foreach ($statement in @(
            'SELECT * FROM pvo.knowledge_item;', 'UPDATE pvo.knowledge_item SET notes = NULL;',
            'SELECT password_hash FROM pvo_ops.owner_account;', 'UPDATE pvo_ops.owner_account SET enabled = true;',
            'SELECT token_hash FROM pvo_ops.session;', 'DELETE FROM pvo_ops.session;',
            'SELECT outcome, request_verifier FROM pvo_ops.operation_receipt;', 'DELETE FROM pvo_ops.operation_receipt;',
            'DELETE FROM pvo_ops.operation_job;', 'CREATE TABLE pvo_ops.illegal_probe (id integer);',
            'SELECT * FROM public.goose_db_version;', "SET ROLE $migrator;")) {
            Check-Denied $statement
        }
        Psql @('-f', (Join-Path $fixtures 'recovery-quarantine.sql')) | Out-Null
    } finally {
        Use-Database $targetPort $targetAdmin $database
        Psql @('-c', "ALTER ROLE $quarantine NOLOGIN PASSWORD NULL;")
    }
    Require-Output (Psql @('-c', "SELECT rolcanlogin, rolpassword IS NULL FROM pg_authid WHERE rolname = '$quarantine';")) `
        'f|t' 'quarantine login disabled and credential removed'
    'Dedicated quarantine login passed all 12 permission denials and was disabled after use.'
    Require-Output (Psql @('-c', $activeSessions)) '0' 'no restored active sessions'
    Require-Output (Psql @('-c', @"
SELECT (SELECT count(*) FROM pvo_ops.session WHERE revoked_at IS NOT NULL),
       (SELECT count(*) FROM pvo_ops.owner_account WHERE restore_epoch > to_timestamp($priorEpoch)
          AND restore_epoch = date_trunc('second', restore_epoch)),
       (SELECT count(*) FROM pvo_ops.operation_receipt WHERE blocked AND request_verifier IS NULL AND outcome IS NULL
          AND restore_epoch < (SELECT restore_epoch FROM pvo_ops.owner_account)),
       (SELECT count(*) FROM pvo_ops.operation_job WHERE state = 'unknown' AND lease_until IS NULL
          AND safe_error_code = 'OUTCOME_UNKNOWN'),
       (SELECT count(*) FROM pvo_ops.operation_job WHERE state = 'completed');
"@)) '1|1|1|1|1' 'restored sessions, receipt, epoch, interrupted job and completed job'
    Require-Output (Snapshot 'pvo') $sourceDomain 'domain rows intact after operational quarantine'
    Require-Output (Psql @('-f', $audit)) '' 'post-quarantine reference integrity audit'
    $recoveryTimer.Stop()
    'Offline quarantine revoked sessions, advanced the epoch, blocked the old receipt and marked the interrupted job unknown.'
    'Simulated local backup age: {0:N1}s. Local outage-to-verification: {1:N1}s.' -f `
        ($outageAt - $backupStartedAt).TotalSeconds, $recoveryTimer.Elapsed.TotalSeconds
    $passed = $true
} finally {
    try {
        try { Stop-Cluster $targetData } finally { Stop-Cluster $sourceData }
        if ($passed) {
            Remove-DrillWorkspace $scratch $tempRoot 'pvo-restore-drill'
            if ($primaryRoot) { Remove-DrillWorkspace $primaryScratch $primaryRoot 'pvo-restore-primary' }
        } elseif (Test-Path -LiteralPath $scratch) {
            Write-Warning "Stopped synthetic recovery workspace retained for diagnostics: $scratch"
            if ($primaryRoot) { Write-Warning "Stopped synthetic source retained for diagnostics: $primaryScratch" }
        }
        if ($separateCopyCreated) {
            $resolvedCopy = (Resolve-Path -LiteralPath $storedCopy).Path
            $copyInfo = Get-Item -LiteralPath $resolvedCopy
            if ($resolvedCopy -ne $storedCopy -or (Split-Path -Parent $resolvedCopy) -ne $recoveryRoot -or
                ($copyInfo.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                throw 'Refusing to clean up an unexpected recovery directory.'
            }
            foreach ($name in $artifactNames) {
                $artifact = Join-Path $resolvedCopy $name
                if (Test-Path -LiteralPath $artifact -PathType Leaf) { Remove-Item -LiteralPath $artifact }
            }
            if (!(Get-ChildItem -LiteralPath $resolvedCopy -Force | Select-Object -First 1)) {
                Remove-Item -LiteralPath $resolvedCopy
            }
        }
    } finally {
        Remove-Item -LiteralPath $key, $wrongKey -ErrorAction SilentlyContinue
        foreach ($name in $envNames) {
            if ($null -eq $priorEnv[$name]) {
                Remove-Item -LiteralPath "Env:$name" -ErrorAction SilentlyContinue
            } else {
                Set-Item -LiteralPath "Env:$name" -Value $priorEnv[$name]
            }
        }
    }
}
