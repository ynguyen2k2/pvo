# PVO — M0 working repository (v0.5)

**Status: implementation started; development-only; M0 NOT complete.**
This is source code, not just a prototype. It is not a release or a runnable prebuilt binary. UI/UX v1.0, API v1.1, Go/Chi and approved domain SQL are preserved in `docs/`. The approval record is `docs/APPROVAL.md`. `docs/ux/Prototype.html` is the earlier simulated design, not the live React app.

## Working directory

The active environment checkout is `/mnt/data/pvo`. Continue editing this directory and use local Git checkpoints. Older source ZIPs are historical snapshots, not the current working tree. Files in the execution environment are not guaranteed to persist across unrelated sessions; retain a copy when needed.

## What's here
- Go session policy, credential hashing, PostgreSQL session adapter, Chi route wiring, three auth handlers, and transaction primitive. Core tests exercise policy/HTTP with fake stores. No linguistic writes enabled.
- Five Goose migration sources (29 domain relations, seed catalog, ja/vi, 4 proposed operational tables and restore epoch). The migration metadata table is additional tooling, not domain data. SQL execution not verified.
- API v1.1, generator config, initial sqlc query sources, React sign-in/sign-out shell, local PostgreSQL Compose, encrypted backup script. No production build, native import, full revision persistence or recovery drill yet. A reusable mutation service, pgx receipt adapter and initial form-component codec are now authored but not wired to domain routes.

## First run on your own PC (disposable data only)
Windows users can use WSL2 with Docker Desktop WSL integration. Commands below are for a POSIX shell in the extracted `pvo/` directory. Do not use a real database or expose the ports remotely. Do not push credentials or private knowledge to Git.

Prerequisites: approved Go 1.27 toolchain, Node 24 LTS, Docker Compose, psql/pg_dump matching PostgreSQL 18, OpenSSL, age, Git, Python with PyYAML/jsonschema for static checks. Tool pins in manifests and scripts are initial candidates; resolve compatible patched releases and run security review before production. No lockfiles fabricated. Install dependencies in the normal network-enabled development environment first.

```sh
git init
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
(cd backend && go mod tidy)
(cd frontend && npm install)
bash infra/scripts/generate.sh
# Generator outputs must be reviewed and compiled; handlers currently authored
# against the contract, not yet wired to generated strict interfaces.
(cd backend && go test -race ./... && go vet ./... && go build -o pvo ./cmd/pvo)
(cd frontend && npm run build)
```

Owner setup is operator-only; no public registration and no default password. In the same shell, supply a strong password without echoing it into history:

```sh
read -rs -p 'New local owner password: ' PVO_INIT_PASSWORD; printf '\n'
printf '%s\n' "$PVO_INIT_PASSWORD" | ./backend/pvo init-owner owner
unset PVO_INIT_PASSWORD
```

Set the development environment (`PVO_DATABASE_URL` as above). The CSRF key is local secret material; keep it stable for the lifetime of the sessions. Changing it invalidates existing sessions. The API is intentionally loopback only and refuses to start without the explicit dev flag.

```sh
export PVO_DEV_ONLY=1
export PVO_ORIGIN=http://localhost:5173
export PVO_CSRF_KEY=$(openssl rand -base64 32)
./backend/pvo
```

In a second terminal, run `cd frontend && npm run dev` and open `http://localhost:5173` exactly. The Vite proxy forwards `/api` to the local Chi server. The secure host-only cookie is retained even for localhost development; browser handling must be verified. Do not weaken cookie security if local sign-in fails; use a trusted local HTTPS configuration. Production TLS, exact same-site origins, role isolation, and proxy topology are not configured by this package. No cloud deployment authorized or performed.

## Reproducible local checks
`bash tests/run-local-core.sh` copies the dependency-free packages into an isolated temporary Go 1.23 module; it does NOT build the Go 1.27 application. `python tests/verify_baseline.py` and `python api/verify_contract.py` check approved schema preservation, route inventory and representative contract payloads. The logs from this turn are in `tests/`.

`bash tests/run-local-normalization.sh` tests the new Go normalization package offline with the local compiler's bundled x/text source. It does not verify the project dependency pin. See the status document for the stream-safe Unicode exception.

## Development gates
Read `docs/IMPLEMENTATION_STATUS.md`. Do not start real capture, load private data, deploy publicly or claim M0 done before the five approved M0 FR acceptance groups pass. Next work: fresh PostgreSQL execution, strict generated API integration, sqlc adapters, integration of durable receipts/expected revisions and complete component serialization, real DB security and conflict tests, role grants, restore drill, lockfiles, CI and Impeccable tooling. The local backup script only creates encrypted backup files; a verified independent restore is not implemented.

## Form history integration test (M0 v0.5)
Only after successful migrations and dependency installation, point the explicit test URL to a migrated **disposable** PostgreSQL 18 database. The test inserts synthetic rows within the existing write transaction, verifies revision/component/origin rows and the head, then rolls them back. Do not use your real knowledge database.

```sh
export PVO_DISPOSABLE_DB=YES
# PVO_DATABASE_URL must already refer to the isolated disposable DB.
export PVO_TEST_DATABASE_URL="$PVO_DATABASE_URL"
(cd backend && go test -v ./internal/persistence -run '^TestFormHistoryPostgresRollback$' -count=1)
```

The test skips without the test URL. It is not evidence of successful production persistence or full M0 acceptance. The form writer is not connected to any HTTP route; all domain writers stay disabled.
