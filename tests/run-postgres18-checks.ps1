[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $PostgresBin,
    [Parameter(Mandatory)] [string] $GoosePath,
    [switch] $MutationIntegration
)

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$fixtures = Join-Path $PSScriptRoot 'postgres'
$migrations = Join-Path $repo 'backend/db/migrations'
$audit = Join-Path $repo 'backend/db/reference/003_integrity_audit.sql'
$suffix = if ($IsWindows -or $env:OS -eq 'Windows_NT') { '.exe' } else { '' }
$PostgresBin = (Resolve-Path -LiteralPath $PostgresBin).Path
$GoosePath = (Resolve-Path -LiteralPath $GoosePath).Path

function PgTool([string] $Name) {
    Join-Path $PostgresBin "$Name$suffix"
}

function Run-Native([string] $Executable, [string[]] $Arguments) {
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Executable exited with code $LASTEXITCODE." }
}

function Psql([string[]] $Arguments) {
    Run-Native (PgTool psql) (@('-X', '-qAt', '-v', 'ON_ERROR_STOP=1') + $Arguments)
}

function Require-Output($Actual, [string] $Expected, [string] $Description) {
    if (($Actual -join "`n") -cne $Expected) { throw "Unexpected result: $Description" }
}

function Check-Audit {
    Require-Output (Psql @('-f', $audit)) '' 'valid fixture must have no reference audit violations'
}

function Check-Denied([string] $Statement) {
    # Use a separate psql session under the actual login role. Verbose output includes SQLSTATE.
    $result = & (PgTool psql) -X -qAt -v ON_ERROR_STOP=1 -v VERBOSITY=verbose -c $Statement 2>&1
    if ($LASTEXITCODE -eq 0 -or ($result -join "`n") -notmatch '\b42501\b') {
        throw "Expected permission denial for role ${env:PGUSER}: $Statement"
    }
}

$admin = 'pvo_check_admin'
$migrator = 'pvo_check_migrator'
$runtime = 'pvo_check_runtime'
$backup = 'pvo_check_backup'
$outsider = 'pvo_check_outsider'
$purge = 'pvo_check_purge'
$resetOperator = 'pvo_check_owner_reset'
$database = 'pvo_check_db'
$accessDatabase = 'pvo_check_access_db'
$passwords = @{}
foreach ($role in @($admin, $migrator, $runtime, $backup, $outsider, $purge, $resetOperator)) {
    $passwords[$role] = [Guid]::NewGuid().ToString('N') + [Guid]::NewGuid().ToString('N')
}

function Set-DatabaseRole([string] $Role) {
    $env:PGUSER = $Role
    $env:PGPASSWORD = $passwords[$Role]
}

$envNames = @('PGHOST', 'PGHOSTADDR', 'PGPORT', 'PGDATABASE', 'PGUSER', 'PGPASSWORD',
    'PGSERVICE', 'PGSERVICEFILE', 'PGOPTIONS', 'PGSSLMODE', 'PGCLIENTENCODING', 'PGTZ',
    'GOOSE_DRIVER', 'GOOSE_DBSTRING', 'PVO_TEST_MUTATION_DATABASE', 'PVO_TEST_RUNTIME_PASSWORD',
    'PVO_TEST_DATABASE_URL', 'PVO_DISPOSABLE_DB', 'PVO_TEST_OWNER_RESET_PASSWORD', 'PVO_DATABASE_URL')
$priorEnv = @{}
foreach ($name in $envNames) { $priorEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }

$tempRoot = [IO.Path]::TrimEndingDirectorySeparator((Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).Path)
$scratch = Join-Path $tempRoot ('pvo-postgres18-check-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $scratch | Out-Null
$data = Join-Path $scratch 'data'
$started = $false
$passed = $false

try {
    $pgVersion = Run-Native (PgTool postgres) @('--version')
    if ($pgVersion -notmatch '\b18(?:\.|$)') { throw "Expected PostgreSQL 18, got $pgVersion." }
    $pgVersion
    Run-Native $GoosePath @('-version')

    foreach ($name in $envNames) { Remove-Item -LiteralPath "Env:$name" -ErrorAction SilentlyContinue }
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
    $listener.Start()
    try { $port = $listener.LocalEndpoint.Port } finally { $listener.Stop() }
    $env:PGHOST = '127.0.0.1'
    $env:PGPORT = [string] $port
    $env:PGSSLMODE = 'disable'
    $env:PGCLIENTENCODING = 'UTF8'
    $env:PGTZ = 'UTC'
    Set-DatabaseRole $admin

    $passwordFile = Join-Path $scratch 'init-password'
    try {
        Set-Content -LiteralPath $passwordFile -Value $passwords[$admin] -Encoding ascii
        Run-Native (PgTool initdb) @('-D', $data, '-U', $admin, '--auth=scram-sha-256',
            "--pwfile=$passwordFile", '--encoding=UTF8', '--locale=C') | Out-Null
    } finally {
        if (Test-Path -LiteralPath $passwordFile) { Remove-Item -LiteralPath $passwordFile }
    }
    Run-Native (PgTool pg_ctl) @('-D', $data, '-l', (Join-Path $scratch 'postgres.log'),
        '-o', "-h 127.0.0.1 -p $port", '-w', 'start')
    $started = $true

    $env:PGDATABASE = 'postgres'
    # Send generated scratch credentials over stdin so they are absent from process arguments.
    $roleSql = foreach ($role in @($migrator, $runtime, $backup, $outsider)) {
        "CREATE ROLE $role LOGIN PASSWORD '$($passwords[$role])';"
    }
    $roleSql += "CREATE ROLE $purge NOLOGIN;"
    $roleSql += "CREATE DATABASE $database OWNER $migrator;"
    $roleSql += "REVOKE CONNECT, TEMPORARY ON DATABASE $database FROM PUBLIC;"
    $roleSql += "GRANT CONNECT ON DATABASE $database TO $runtime, $backup, $outsider, $purge;"
    $roleSql | & (PgTool psql) -X -q -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) { throw 'Failed to initialize the synthetic database roles.' }
    $env:PGDATABASE = $database
    Set-DatabaseRole $migrator
    $env:GOOSE_DRIVER = 'postgres'
    $env:GOOSE_DBSTRING = "postgres://$migrator@127.0.0.1:$port/$database`?sslmode=disable"
    $gooseFlags = @('-dir', $migrations, '-table', 'public.goose_db_version')

    Run-Native $GoosePath ($gooseFlags + @('up-to', '2'))
    Psql @('-f', (Join-Path $fixtures 'domain-fixture.sql'))
    Check-Audit
    Require-Output (Psql @('-c', 'SELECT code FROM pvo.language ORDER BY code;')) 'en' 'version 2 language seed'
    $domainBefore = Psql @('-v', 'fixture_schema=pvo', '-f', (Join-Path $fixtures 'snapshot.sql'))

    Run-Native $GoosePath ($gooseFlags + @('up-to', '4'))
    Psql @('-f', (Join-Path $fixtures 'operations-fixture.sql'))
    $opsBefore = Psql @('-v', 'fixture_schema=pvo_ops', '-f', (Join-Path $fixtures 'snapshot.sql'))
    Run-Native $GoosePath ($gooseFlags + @('up'))
    Run-Native $GoosePath ($gooseFlags + @('up'))
    Require-Output (Psql @('-v', 'fixture_schema=pvo', '-f', (Join-Path $fixtures 'snapshot.sql'))) `
        ($domainBefore -join "`n") 'all pre-existing domain rows after upgrade'
    Require-Output (Psql @('-v', 'fixture_schema=pvo_ops', '-f', (Join-Path $fixtures 'snapshot.sql'))) `
        ($opsBefore -join "`n") 'all operational rows except the added restore epoch field'
    $catalog = @'
SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = 'pvo'),
       (SELECT count(*) FROM pg_views WHERE schemaname = 'pvo'),
       (SELECT count(*) FROM pg_tables WHERE schemaname = 'pvo_ops'),
       (SELECT string_agg(code, ',' ORDER BY code) FROM pvo.language),
       (SELECT count(*) FROM pvo.knowledge_type), (SELECT count(*) FROM pvo.classification_dimension),
       (SELECT count(*) FROM pvo.relationship_type), (SELECT count(*) FROM pvo.classification_value),
       (SELECT max(version_id) FROM public.goose_db_version WHERE is_applied),
       (SELECT extract(epoch FROM restore_epoch)::integer FROM pvo_ops.owner_account),
       (SELECT count(*) FROM pg_namespace WHERE nspname IN ('pvo', 'pvo_ops') AND nspowner = current_user::regrole);
'@
    Require-Output (Psql @('-c', $catalog)) '29|4|4|en,ja,vi|12|8|13|51|5|0|2' 'upgraded catalog, restore epoch, and ownership'
    $inheritance = @'
SELECT a.state, v.label FROM pvo.effective_assignment a
JOIN pvo.classification_dimension d ON d.id = a.dimension_id
JOIN pvo.effective_value e ON e.context_id = a.context_id AND e.dimension_id = d.id
JOIN pvo.classification_value v ON v.id = e.value_id
WHERE a.context_id = '20000000-0000-4000-8000-000000000004' AND d.code = 'tone';
'@
    Require-Output (Psql @('-c', $inheritance)) 'inherited|Neutral' 'synthetic usage inherits meaning Tone'
    Check-Audit
    'Populated upgrade through versions 2, 4 and 5 passed; fingerprints, catalog and audit verified.'

    Psql @('-f', (Join-Path $fixtures 'constraints.sql'))
    $diagnosticFixture = @'
BEGIN;
INSERT INTO pvo.classification_assignment (context_id, dimension_id, state)
SELECT '20000000-0000-4000-8000-000000000004', id, 'inherited'
FROM pvo.classification_dimension WHERE code = 'topic';
'@
    Require-Output (Psql @('-c', $diagnosticFixture, '-f', $audit, '-c', 'ROLLBACK;')) `
        'assignment_state_or_count|20000000-0000-4000-8000-000000000004' 'reference audit detects a service-level assignment violation'
    Check-Audit
    'Structural constraint checks and the rolled-back audit detection probe passed.'

    Set-DatabaseRole $outsider
    Check-Denied 'SELECT code FROM pvo.language;'
    Check-Denied 'SELECT username FROM pvo_ops.owner_account;'
    Set-DatabaseRole $admin
    Psql @('-c', "REVOKE CONNECT ON DATABASE $database FROM $outsider;")
    Set-DatabaseRole $outsider
    $connectionDenied = & (PgTool psql) -X -qAt -c 'SELECT 1;' 2>&1
    if ($LASTEXITCODE -eq 0 -or ($connectionDenied -join "`n") -notmatch 'permission denied for database') {
        throw 'Expected PostgreSQL to reject the outsider connection after CONNECT was revoked.'
    }
    Set-DatabaseRole $runtime
    Check-Denied 'SELECT code FROM pvo.language;'
    Set-DatabaseRole $migrator
    Psql @('-f', (Join-Path $fixtures 'candidate-grants.sql'))
    Set-DatabaseRole $runtime
    Require-Output (Psql @('-c', "SELECT string_agg(code, ',' ORDER BY code) FROM pvo.language;")) 'en,ja,vi' 'runtime catalog read'
    $runtimeAuth = @'
BEGIN;
SELECT username FROM pvo_ops.owner_account;
INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at)
SELECT decode(repeat('44', 32), 'hex'), id, credential_version, decode(repeat('55', 32), 'hex'),
       '2026-01-01 00:00:00+00', '2026-01-08 00:00:00+00', '2026-01-01 00:00:00+00'
FROM pvo_ops.owner_account WHERE username = 'synthetic-owner';
UPDATE pvo_ops.session SET last_seen_at = '2026-01-01 00:01:00+00', revoked_at = '2026-01-01 00:02:00+00'
WHERE token_hash = decode(repeat('44', 32), 'hex');
SELECT count(*) FROM pvo_ops.session WHERE revoked_at IS NOT NULL;
ROLLBACK;
'@
    Require-Output (Psql @('-c', $runtimeAuth)) "synthetic-owner`n1" 'runtime authentication queries'
    Require-Output (Psql @('-c', @'
SELECT blocked, outcome IS NOT NULL FROM pvo_ops.operation_receipt
WHERE idempotency_key = 'synthetic-receipt';
'@)) 'f|t' 'runtime can read permitted receipt columns'
    foreach ($statement in @('SELECT * FROM pvo.knowledge_item;', 'SELECT * FROM pvo_ops.operation_receipt;',
        'SELECT request_verifier FROM pvo_ops.operation_receipt;', 'SELECT * FROM pvo_ops.operation_job;',
        'INSERT INTO pvo_ops.operation_receipt (idempotency_key) VALUES (''forbidden-probe'');',
        'UPDATE pvo_ops.operation_receipt SET blocked = true;', 'DELETE FROM pvo_ops.operation_receipt;',
        'SELECT * FROM public.goose_db_version;', 'UPDATE pvo.language SET label = label;',
        'UPDATE pvo_ops.owner_account SET enabled = true;', 'UPDATE pvo_ops.owner_account SET restore_epoch = now();',
        'DELETE FROM pvo_ops.session;',
        'TRUNCATE pvo_ops.session;', 'CREATE TABLE pvo.illegal_probe (id integer);',
        'CREATE TABLE public.illegal_probe (id integer);', 'CREATE TEMP TABLE illegal_probe (id integer);',
        'ALTER TABLE pvo_ops.session ADD COLUMN illegal_probe text;',
        'CREATE SCHEMA illegal_probe;', "SET ROLE $migrator;", "SET ROLE $purge;",
        'UPDATE pvo.revision_component SET retained_value = NULL WHERE false;')) {
        Check-Denied $statement
    }
    Require-Output (Psql @('-c', "SELECT has_table_privilege(current_user, 'pvo.language', 'SELECT WITH GRANT OPTION');")) `
        'f' 'runtime role cannot delegate catalog access'
    Require-Output (Psql @('-c', "SELECT has_column_privilege(current_user, 'pvo_ops.operation_receipt', 'outcome', 'SELECT WITH GRANT OPTION');")) `
        'f' 'runtime role cannot delegate receipt access'
    # Treat the approved review candidate as an allowlist. A grant on any new
    # application column is visible here even when a specific deny probe misses it.
    $runtimeColumnReview = @'
WITH expected (schema_name, table_name, privilege, columns) AS (
  VALUES
    ('pvo', 'language', 'SELECT', ARRAY['id', 'code', 'label']),
    ('pvo_ops', 'owner_account', 'SELECT', ARRAY['id', 'username', 'password_hash', 'credential_version', 'enabled', 'restore_epoch']),
    ('pvo_ops', 'session', 'SELECT', ARRAY['token_hash', 'owner_id', 'credential_version', 'csrf_hash', 'issued_at', 'expires_at', 'last_seen_at', 'revoked_at']),
    ('pvo_ops', 'session', 'INSERT', ARRAY['token_hash', 'owner_id', 'credential_version', 'csrf_hash', 'issued_at', 'expires_at', 'last_seen_at']),
    ('pvo_ops', 'session', 'UPDATE', ARRAY['last_seen_at', 'revoked_at']),
    ('pvo_ops', 'operation_receipt', 'SELECT', ARRAY['owner_id', 'idempotency_key', 'restore_epoch', 'blocked', 'expires_at', 'outcome'])
), expected_columns AS (
  SELECT schema_name, table_name, privilege, unnest(columns) AS field FROM expected
), app_relations AS (
  SELECT c.oid, n.nspname::text AS schema_name, c.relname::text AS table_name
  FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
  WHERE n.nspname IN ('pvo', 'pvo_ops') AND c.relkind IN ('r', 'p', 'v', 'm', 'f')
), actual_columns AS (
  SELECT r.schema_name, r.table_name, p.privilege, a.attname::text AS field
  FROM app_relations r JOIN pg_catalog.pg_attribute a ON a.attrelid = r.oid
  CROSS JOIN (VALUES ('SELECT'), ('INSERT'), ('UPDATE'), ('REFERENCES')) p(privilege)
  WHERE a.attnum > 0 AND NOT a.attisdropped
    AND has_column_privilege(current_user, r.oid, a.attnum, p.privilege)
), extra_columns AS (
  SELECT * FROM actual_columns EXCEPT SELECT * FROM expected_columns
), missing_columns AS (
  SELECT * FROM expected_columns EXCEPT SELECT * FROM actual_columns
)
SELECT 'extra', schema_name, table_name, privilege, field FROM extra_columns
UNION ALL
SELECT 'missing', schema_name, table_name, privilege, field FROM missing_columns
UNION ALL
SELECT 'grant option', schema_name, table_name, p.privilege, a.attname::text
FROM app_relations r JOIN pg_catalog.pg_attribute a ON a.attrelid = r.oid
CROSS JOIN (VALUES ('SELECT'), ('INSERT'), ('UPDATE'), ('REFERENCES')) p(privilege)
WHERE a.attnum > 0 AND NOT a.attisdropped
  AND has_column_privilege(current_user, r.oid, a.attnum, p.privilege || ' WITH GRANT OPTION')
UNION ALL
SELECT 'table permission', schema_name, table_name, p.privilege, ''
FROM app_relations r
CROSS JOIN (VALUES ('DELETE'), ('TRUNCATE'), ('TRIGGER'), ('MAINTAIN')) p(privilege)
WHERE has_table_privilege(current_user, r.oid, p.privilege)
ORDER BY 1, 2, 3, 4, 5;
'@
    Require-Output (Psql @('-c', $runtimeColumnReview)) '' 'runtime privilege allowlist for all application relations'
    'Runtime role matched all 32 expected column privileges and held no extra application column privileges, grant options, or maintenance privileges.'
    'Runtime receipt reads passed. PostgreSQL denied receipt writes, verifier reads, delegation and epoch updates.'

    Set-DatabaseRole $backup
    Require-Output (Psql @('-c', 'SELECT count(*) FROM pvo.knowledge_item; SELECT count(*) FROM pvo_ops.session;')) `
        "2`n1" 'backup reads domain and operations; runtime changes rolled back'
    Check-Denied 'UPDATE pvo.knowledge_item SET notes = NULL;'
    Check-Denied 'DELETE FROM pvo_ops.session;'
    Check-Denied 'UPDATE pvo_ops.operation_receipt SET blocked = true;'
    Check-Denied 'UPDATE pvo_ops.owner_account SET restore_epoch = now();'
    Check-Denied 'CREATE TEMP TABLE illegal_probe (id integer);'
    Check-Denied "SELECT nextval('public.goose_db_version_id_seq');"
    Check-Denied "SET ROLE $migrator;"
    Check-Denied "SET ROLE $purge;"
    Check-Denied 'UPDATE pvo.revision_component SET retained_value = NULL WHERE false;'
    $dump = Join-Path $scratch 'synthetic-check.dump'
    Run-Native (PgTool pg_dump) @('--format=custom', '--file', $dump)
    $archive = (Run-Native (PgTool pg_restore) @('--list', $dump)) -join "`n"
    foreach ($entry in @('pvo knowledge_item', 'pvo_ops session', 'public goose_db_version')) {
        if ($archive -notlike "*TABLE DATA $entry *") { throw "Synthetic dump missing $entry." }
    }
    if ($archive -notlike '*SEQUENCE SET public goose_db_version_id_seq *') { throw 'Synthetic dump missing the Goose ledger sequence state.' }
    'Migration-only ownership, explicit database CONNECT and TEMPORARY boundaries, runtime least privilege and backup read/dump checks passed.'

    if ($MutationIntegration) {
        Set-DatabaseRole $migrator
        $env:PVO_TEST_MUTATION_DATABASE = $env:GOOSE_DBSTRING
        $env:PVO_TEST_RUNTIME_PASSWORD = $passwords[$runtime]
        Push-Location (Join-Path $repo 'backend')
        try {
            Run-Native 'go' @('test', '-race', '-count=1', '-v', '-run', '^TestMutationPostgres$', './internal/persistence')
        } finally {
            Pop-Location
        }
        Check-Audit
        'PostgreSQL mutation, HTTP receipt reconciliation and final reference audit checks passed.'

        Set-DatabaseRole $admin
        # A fresh empty database keeps the reset test independent of the main fixtures and singleton owner.
        @(
            "CREATE ROLE $resetOperator LOGIN PASSWORD '$($passwords[$resetOperator])';"
            "CREATE DATABASE $accessDatabase OWNER $migrator;"
            "REVOKE CONNECT, TEMPORARY ON DATABASE $accessDatabase FROM PUBLIC;"
            "GRANT CONNECT ON DATABASE $accessDatabase TO $runtime, $resetOperator;"
        ) | & (PgTool psql) -X -q -v ON_ERROR_STOP=1
        if ($LASTEXITCODE -ne 0) { throw 'Failed to initialize the disposable owner reset roles.' }
        try {
            $env:PGDATABASE = $accessDatabase
            Set-DatabaseRole $migrator
            $env:GOOSE_DBSTRING = "postgres://$migrator@127.0.0.1:$port/$accessDatabase`?sslmode=disable"
            Run-Native $GoosePath ($gooseFlags + @('up'))
            Psql @('-f', (Join-Path $fixtures 'owner-reset-grants.sql'))
            # Reuse the runtime ACL. The backup role has no CONNECT grant for this database.
            Psql @('-f', (Join-Path $fixtures 'candidate-grants.sql'))
            Set-DatabaseRole $resetOperator
            foreach ($statement in @(
                'SELECT password_hash FROM pvo_ops.owner_account;',
                'SELECT token_hash FROM pvo_ops.session;',
                'UPDATE pvo_ops.owner_account SET restore_epoch = now();',
                'UPDATE pvo_ops.owner_account SET enabled = true;',
                'SELECT outcome FROM pvo_ops.operation_receipt;',
                'SELECT * FROM pvo.knowledge_item;',
                'CREATE TEMP TABLE illegal_probe (id integer);',
                "SET ROLE $migrator;"
            )) {
                Check-Denied $statement
            }
            Set-DatabaseRole $migrator
            $env:PVO_DISPOSABLE_DB = 'YES'
            $env:PVO_TEST_DATABASE_URL = $env:GOOSE_DBSTRING
            $env:PVO_TEST_OWNER_RESET_PASSWORD = $passwords[$resetOperator]
            $cli = Join-Path $scratch "pvo-check$suffix"
            Push-Location (Join-Path $repo 'backend')
            try {
                Run-Native 'go' @('test', '-race', '-count=1', '-v', '-run', '^TestOwnerResetPostgres$', './internal/persistence')
                Run-Native 'go' @('build', '-o', $cli, './cmd/pvo')
            } finally {
                Pop-Location
            }
            $env:PVO_DATABASE_URL = $env:GOOSE_DBSTRING
            'synthetic-initial-cli-password' | & $cli init-owner synthetic-cli-owner
            if ($LASTEXITCODE -ne 0) { throw 'Could not provision the disposable CLI owner.' }
            Psql @('-c', @'
INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version, csrf_hash,
                             issued_at, expires_at, last_seen_at, recent_auth_until)
SELECT decode(repeat('66', 32), 'hex'), id, credential_version, decode(repeat('77', 32), 'hex'),
       statement_timestamp(), statement_timestamp() + interval '1 hour',
       statement_timestamp(), statement_timestamp() + interval '5 minutes'
FROM pvo_ops.owner_account WHERE username = 'synthetic-cli-owner';
'@)
            Set-DatabaseRole $resetOperator
            $env:PVO_DATABASE_URL = "postgres://$resetOperator@127.0.0.1:$port/$accessDatabase`?sslmode=disable"
            'synthetic-replacement-cli-password' | & $cli owner reset synthetic-cli-owner
            if ($LASTEXITCODE -ne 0) { throw 'The restricted owner-reset CLI failed.' }
            Set-DatabaseRole $migrator
            Require-Output (Psql @('-c', @'
SELECT a.credential_version, s.revoked_at IS NOT NULL, s.recent_auth_until IS NULL
FROM pvo_ops.owner_account a JOIN pvo_ops.session s ON s.owner_id = a.id
WHERE a.username = 'synthetic-cli-owner';
'@)) '2|t|t' 'restricted CLI increments version and revokes the current session'
            'The built owner-reset CLI passed with the dedicated PostgreSQL role.'
        } finally {
            Set-DatabaseRole $admin
            $env:PGDATABASE = $database
            Psql @('-c', "ALTER ROLE $resetOperator NOLOGIN PASSWORD NULL;")
            Require-Output (Psql @('-c', "SELECT rolcanlogin, rolpassword IS NULL FROM pg_authid WHERE rolname = '$resetOperator';")) `
                'f|t' 'owner reset login disabled and credential removed'
            Set-DatabaseRole $migrator
        }
    }

    Set-DatabaseRole $migrator
    Psql @('-f', (Join-Path $fixtures 'purge-role-grants.sql'))
    Psql @('-c', @'
INSERT INTO pvo_ops.operation_receipt (owner_id, idempotency_key, restore_epoch, operation_kind,
    request_verifier, outcome, committed_at, expires_at)
SELECT owner_id, 'synthetic-purge-control', restore_epoch, operation_kind,
    request_verifier, outcome, committed_at, expires_at
FROM pvo_ops.operation_receipt WHERE idempotency_key = 'synthetic-receipt';
'@)
    $purgeState = @'
SELECT r.retention, target.component_state, target.retained_value IS NOT NULL,
       other.component_state, other.retained_value IS NOT NULL,
       receipt.blocked, receipt.request_verifier IS NOT NULL, receipt.outcome IS NOT NULL
FROM pvo.revision r
JOIN pvo.revision_component target ON target.revision_id = r.id AND target.component_key = 'text'
JOIN pvo.revision_component other ON other.revision_id = r.id AND other.component_key = 'owner'
CROSS JOIN pvo_ops.operation_receipt receipt
WHERE r.id = '20000000-0000-4000-8000-000000000105'
  AND receipt.idempotency_key = 'synthetic-receipt';
'@
    $beforePurge = 'complete|retained|t|retained|t|f|t|t'
    Require-Output (Psql @('-c', $purgeState)) $beforePurge 'synthetic history and receipt before probe'
    $unrelatedRows = @'
SELECT to_jsonb(c) FROM pvo.revision_component c
WHERE NOT (revision_id = '20000000-0000-4000-8000-000000000105' AND component_key = 'text')
ORDER BY revision_id, component_key;
SELECT to_jsonb(f) FROM pvo.form f ORDER BY id;
SELECT to_jsonb(r) FROM pvo_ops.operation_receipt r
WHERE idempotency_key <> 'synthetic-receipt' ORDER BY owner_id, idempotency_key;
'@
    $beforeUnrelated = (Psql @('-c', $unrelatedRows)) -join "`n"

    Set-DatabaseRole $admin
    "ALTER ROLE $purge LOGIN PASSWORD '$($passwords[$purge])';" | & (PgTool psql) -X -q -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) { throw 'Failed to enable the disposable purge login.' }
    try {
        Set-DatabaseRole $purge
        $deniedPurge = @(
            'SELECT retained_value FROM pvo.revision_component;',
            'SELECT request_verifier FROM pvo_ops.operation_receipt;',
            'SELECT outcome FROM pvo_ops.operation_receipt;',
            'SELECT password_hash FROM pvo_ops.owner_account;',
            'SELECT token_hash FROM pvo_ops.session;',
            'UPDATE pvo.form SET text = ''forbidden'' WHERE false;',
            'UPDATE pvo.identity SET disposition = ''erased'' WHERE false;',
            'UPDATE pvo.revision SET predecessor_id = NULL WHERE false;',
            'DELETE FROM pvo.revision_component_origin WHERE false;',
            'DELETE FROM pvo.revision_component WHERE false;',
            'DELETE FROM pvo_ops.operation_receipt WHERE false;',
            'UPDATE pvo_ops.owner_account SET restore_epoch = now() WHERE false;',
            'TRUNCATE pvo_ops.operation_receipt;',
            'CREATE TABLE pvo.illegal_purge_probe (id integer);',
            'SELECT * FROM public.goose_db_version;',
            "SET ROLE $migrator;",
            "SET ROLE $backup;"
        )
        foreach ($statement in $deniedPurge) { Check-Denied $statement }
        "Disposable purge login passed $($deniedPurge.Count) permission-denial checks."

        $probe = Join-Path $fixtures 'purge-role-probe.sql'
        Psql @('-v', 'commit_probe=false', '-f', $probe) | Out-Null
        Set-DatabaseRole $migrator
        Require-Output (Psql @('-c', $purgeState)) $beforePurge 'rollback kept history and receipt together'
        Set-DatabaseRole $purge
        Psql @('-v', 'commit_probe=true', '-f', $probe) | Out-Null
    } finally {
        Set-DatabaseRole $admin
        Psql @('-c', "ALTER ROLE $purge NOLOGIN PASSWORD NULL;")
    }
    Require-Output (Psql @('-c', "SELECT rolcanlogin, rolpassword IS NULL FROM pg_authid WHERE rolname = '$purge';")) `
        'f|t' 'purge login disabled and credential removed'
    Set-DatabaseRole $migrator
    Require-Output (Psql @('-c', $purgeState)) 'partial|redacted|f|retained|t|t|f|f' 'committed redaction and blocked receipt marker'
    Require-Output (Psql @('-c', $unrelatedRows)) $beforeUnrelated 'unrelated history, forms and receipts preserved'
    Check-Audit
    'Purge privilege probe verified rollback, committed redaction and receipt blocking, final audit, and login disablement.'
    $passed = $true
} finally {
    try {
        if ($started) { Run-Native (PgTool pg_ctl) @('-D', $data, '-m', 'fast', '-w', 'stop') }
        if ($passed) {
            $resolved = (Resolve-Path -LiteralPath $scratch).Path
            if ((Split-Path -Parent $resolved) -ne $tempRoot -or (Split-Path -Leaf $resolved) -notlike 'pvo-postgres18-check-*') {
                throw 'Refusing to remove a path outside the test run directory.'
            }
            Remove-Item -LiteralPath $resolved -Recurse
        } else {
            Write-Warning "Stopped fixture directory retained for diagnostics: $scratch"
        }
    } finally {
        foreach ($name in $envNames) {
            if ($null -eq $priorEnv[$name]) {
                Remove-Item -LiteralPath "Env:$name" -ErrorAction SilentlyContinue
            } else {
                Set-Item -LiteralPath "Env:$name" -Value $priorEnv[$name]
            }
        }
    }
}
