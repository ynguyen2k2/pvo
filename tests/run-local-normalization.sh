#!/usr/bin/env bash
# Offline verification only. Uses the compiler's bundled x/text source, not the
# pinned project dependency. Nothing is vendored into the working repository.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
vendor=$(go env GOROOT)/src/vendor
version=$(awk '/^# golang.org\/x\/text v/ {print $3; exit}' "$vendor/modules.txt")
test -n "$version"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/internal"
cp -r "$root/backend/internal/normalization" "$tmp/internal/"
cp -r "$vendor/golang.org/x/text" "$tmp/xtext"
printf 'module golang.org/x/text\n\ngo 1.23.0\n' > "$tmp/xtext/go.mod"
printf 'module pvo.local/backend\n\ngo 1.23.0\nrequire golang.org/x/text %s\nreplace golang.org/x/text => ./xtext\n' "$version" > "$tmp/go.mod"
cd "$tmp"
printf 'Offline normalization: %s; toolchain bundled x/text %s\n' "$(go version)" "$version"
go test -race -v ./internal/normalization
go vet ./internal/normalization
