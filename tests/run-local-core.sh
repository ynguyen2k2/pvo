#!/usr/bin/env bash
# Run stdlib-only packages on the local older Go compiler, without pretending
# that the approved Go 1.27 module or external dependencies have built.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/internal"
cp -r "$root/backend/internal/access" "$root/backend/internal/httpapi" "$root/backend/internal/operations" "$root/backend/internal/history" "$tmp/internal/"
printf 'module pvo.local/backend\n\ngo 1.23.0\n' > "$tmp/go.mod"
cd "$tmp"
GOTOOLCHAIN=local GOPROXY=off go test -race -v ./internal/...
GOTOOLCHAIN=local GOPROXY=off go vet ./internal/...
