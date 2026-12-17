#!/usr/bin/env bash
# Operator command. Only for a fresh disposable local database at this stage.
set -euo pipefail
: "${PVO_DATABASE_URL:?Set local development DB URL}"
: "${PVO_DISPOSABLE_DB:?Set to YES only for a disposable DB}"
test "$PVO_DISPOSABLE_DB" = YES
root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root/backend"
GOOSE_DRIVER=postgres GOOSE_DBSTRING="$PVO_DATABASE_URL" go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir db/migrations up
