#!/usr/bin/env bash
# Local operator backup prototype: encrypted file only. Not verified recovery.
set -euo pipefail
umask 077
: "${PVO_BACKUP_DATABASE_URL:?set connection URL for development database}"
: "${PVO_AGE_RECIPIENT:?set public age recipient}"
: "${PVO_BACKUP_DIR:?set backup directory on independent storage}"
for cmd in pg_dump age sha256sum mktemp; do command -v "$cmd" >/dev/null; done
mkdir -p "$PVO_BACKUP_DIR"
file="$PVO_BACKUP_DIR/pvo-$(date -u +%Y%m%dT%H%M%SZ)-$$.dump.age"
tmp=$(mktemp "$PVO_BACKUP_DIR/.pvo-backup.XXXXXXXX")
trap 'rm -f "$tmp"' EXIT
PGDATABASE="$PVO_BACKUP_DATABASE_URL" pg_dump --format=custom --no-password | age -r "$PVO_AGE_RECIPIENT" > "$tmp"
test -s "$tmp"
# Never overwrite a prior backup.
ln "$tmp" "$file"
sha256sum "$file" > "$file.sha256"
printf 'Encrypted backup created; restoration and independent storage not verified.\n'
