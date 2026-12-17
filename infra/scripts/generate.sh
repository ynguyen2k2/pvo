#!/usr/bin/env bash
# Requires the approved Go runtime, Node LTS, and a migrated disposable database.
set -euo pipefail
: "${PVO_DATABASE_URL:?Set the migrated local development DB URL}"
root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root/backend"
CGO_ENABLED=0 go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate
(cd internal/generated/api && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -config oapi-codegen.yaml ../../../../api/openapi.yaml)
cd "$root/frontend"
npm run generate
