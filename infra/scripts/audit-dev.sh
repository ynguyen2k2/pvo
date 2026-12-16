#!/usr/bin/env bash
set -euo pipefail
: "${PVO_DATABASE_URL:?Set local development DB URL}"
root=$(cd "$(dirname "$0")/../.." && pwd)
out=$(PGDATABASE="$PVO_DATABASE_URL" psql -X -qAt -v ON_ERROR_STOP=1 -f "$root/backend/db/reference/003_integrity_audit.sql")
if [[ -n "$out" ]]; then printf 'Integrity audit found violations; inspect the disposable database locally.\n' >&2; exit 1; fi
printf 'Reference diagnostic queries returned no violations. This is not full acceptance.\n'
