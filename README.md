# PVO — M0 working repository (v0.3)

**Status: implementation started; development-only; M0 NOT complete.**
This is source code, not just a prototype. It is not a release or a runnable prebuilt binary. UI/UX v1.0, API v1.1, Go/Chi and approved domain SQL are preserved in `docs/`. The approval record is `docs/APPROVAL.md`. `docs/ux/Prototype.html` is the earlier simulated design, not the live React app.

## Working directory

The active working tree is `D:\Desktop\Project\go\pvo`. The local Git history begins with a byte-for-byte import of the v0.3 source snapshot. Continue editing this directory and use local Git checkpoints. Keep ZIPs as portable snapshots.

## What's here
- Go session policy, credential hashing, PostgreSQL session adapter, Chi route wiring, three auth handlers, and transaction primitive. Core tests exercise policy/HTTP with fake stores. No linguistic writes enabled.
- Five Goose migrations covering 29 domain tables, seed data including ja/vi, four proposed operational tables and the restore epoch. The fresh PostgreSQL 18 verification is recorded in `docs/IMPLEMENTATION_STATUS.md`.
- API v1.1, generated Go and TypeScript API types, sqlc catalog queries, React sign-in/sign-out shell, local PostgreSQL Compose, and an encrypted backup script. The mutation service, pgx receipt adapter and initial form-component codec remain outside the domain routes. The local recovery drill is available below.

## First run on your own PC (disposable data only)
Windows users can use WSL2 with Docker Desktop WSL integration. Commands below are for a POSIX shell in the extracted `pvo/` directory. Do not use a real database or expose the ports remotely. Do not push credentials or private knowledge to Git.

Prerequisites include a patched Go 1.27 toolchain, Node 24 LTS, Docker Compose, psql/pg_dump matching PostgreSQL 18, OpenSSL, age, Git and Python with PyYAML, jsonschema and openapi-spec-validator. Go and npm dependency locks record the versions for the development build. Dependency security review remains a release gate.

```sh
cp .env.example .env
# Edit .env and set a strong local PVO_DB_PASSWORD (hex avoids URL encoding issues).
# For example use the OUTPUT of: openssl rand -hex 24
# Keep it local and out of shell history/Git.
docker compose up -d db
docker compose ps
# Set PVO_DATABASE_URL in your shell to the local pvo_dev DB;
# postgres://pvo_dev:<your-password>@127.0.0.1:5432/pvo_dev?sslmode=disable
# Use a URL-encoded password. sslmode=disable ONLY for local disposable loopback.
export PVO_DISPOSABLE_DB=YES
bash infra/scripts/migrate-dev.sh
bash infra/scripts/audit-dev.sh
```

If migration or audit fails, stop. Preserve diagnostics; do not stamp migration versions or delete existing data to bypass errors. Use an isolated fresh database and review the SQL. Docker image tag is not a digest pin yet.

```sh
(cd backend && go mod download)
(cd frontend && npm ci)
# Regenerate against the migrated disposable database after generator inputs change.
# bash infra/scripts/generate.sh
(cd backend && go test -race ./... && go vet ./... && go build -o pvo ./cmd/pvo)
(cd frontend && npm run build)
```

Owner setup is operator-only; no public registration and no default password. In the same shell, supply a strong password without echoing it into history:

```sh
read -rs -p 'New local owner password: ' PVO_INIT_PASSWORD; printf '\n'
printf '%s\n' "$PVO_INIT_PASSWORD" | ./backend/pvo init-owner owner
unset PVO_INIT_PASSWORD
```

To reset an existing owner's password, use the local operator credentials for the same database and supply the new password through standard input:

```sh
read -rs -p 'New local owner password: ' PVO_RESET_PASSWORD; printf '\n'
printf '%s\n' "$PVO_RESET_PASSWORD" | ./backend/pvo owner reset owner
unset PVO_RESET_PASSWORD
```

A successful reset revokes existing sessions. Sign in again with the new password. An account that was disabled stays disabled.

Set the development environment (`PVO_DATABASE_URL` as above). The CSRF key is local secret material; keep it stable for the lifetime of the sessions. Changing it invalidates existing sessions. The API is intentionally loopback only and refuses to start without the explicit dev flag.

```sh
export PVO_DEV_ONLY=1
export PVO_ORIGIN=http://localhost:5173
export PVO_CSRF_KEY=$(openssl rand -base64 32)
./backend/pvo
```

In a second terminal, run `cd frontend && npm run dev` and open `http://localhost:5173` exactly. The Vite proxy forwards `/api` to the local Chi server. The secure host-only cookie is retained even for localhost development; browser handling must be verified. Do not weaken cookie security if local sign-in fails; use a trusted local HTTPS configuration. Production TLS, exact same-site origins, role isolation, and proxy topology are not configured by this package. No cloud deployment authorized or performed.

## Reproducible local checks
`python tests/verify_baseline.py` and `python api/verify_contract.py` check approved schema preservation, route inventory and representative contract payloads. For independent OpenAPI validation, run `python -m openapi_spec_validator api/openapi.yaml`. `bash tests/run-local-core.sh` remains available for isolated offline checks of the standard-library packages with Go 1.23.

`bash tests/run-local-normalization.sh` tests the new Go normalization package offline with the local compiler's bundled x/text source. It does not verify the project dependency pin. See the status document for the stream-safe Unicode exception.

With PostgreSQL 18 client and server binaries, Goose 3.24.1 and PowerShell 7 available, run the populated upgrade, constraints and candidate database role checks from the repository root:

```powershell
./tests/run-postgres18-checks.ps1 -PostgresBin '<PostgreSQL 18 bin directory>' -GoosePath '<Goose executable>'
```

The runner creates a separate loopback cluster with synthetic data and stops it on exit. Candidate grants apply only inside that cluster. The backup role check takes a temporary logical dump and checks its table of contents. Add `-MutationIntegration` with the backend Go toolchain and race detector available to run the PostgreSQL connection-loss and HTTPS receipt checks, plus the built owner-reset CLI under a separate PostgreSQL login.

To rehearse encrypted recovery, run the following with PostgreSQL 18, Goose 3.24.1, age 1.4.0 (`age` and `age-keygen`), and Bash available. On Windows, use Git Bash for `-BashPath`.

```powershell
./tests/run-postgres18-restore-drill.ps1 -PostgresBin '<PostgreSQL 18 bin directory>' -GoosePath '<Goose executable>' -AgeBin '<age bin directory>' -BashPath '<Bash executable>'
```

The drill starts a source and a recovery cluster with synthetic data, streams an encrypted database and role backup, verifies a separate local copy, and restores it with the source offline. After verifying restored rows, permissions and migration state, it uses a temporary quarantine login on the recovery cluster to revoke restored sessions, block old receipts and mark interrupted jobs unknown. It then disables the login and clears its credential. Use a password-free `PVO_BACKUP_DATABASE_URL` with the backup script and supply credentials through libpq separately, such as with `PGPASSFILE`. To exercise a separate physical disk, pass an existing directory on that disk as -PrimaryScratchRoot. The source and its staging use that directory, while the encrypted copy and target use the usual temporary directory. Confirm the disks are physically distinct before recording this evidence. Pass an existing approved backup directory as -RecoveryCopyRoot to exercise a separately selected location. The drill publishes encrypted artifacts there and retrieves them after the source stops. The measured timings apply to the local fixture. Off-instance storage, retention, and production cutover require separate verification.

## Development gates
Read `docs/IMPLEMENTATION_STATUS.md`. The five approved M0 acceptance groups must pass before M1 or a release. Remaining work includes strict generated API integration, sqlc adapters, durable receipts and revision persistence, populated upgrade and database role checks, conflict and recovery drills, CI, and Impeccable tooling.
