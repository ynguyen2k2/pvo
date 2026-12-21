#!/usr/bin/env bash
# Local operator backup prototype: encrypted file only. Not verified recovery.
set -euo pipefail
umask 077
: "${PVO_BACKUP_DATABASE_URL:?set a password-free connection URL for the development database}"
: "${PVO_AGE_RECIPIENT:?set public age recipient}"
: "${PVO_BACKUP_DIR:?set backup directory on independent storage}"
# Connection strings passed to pg_dump can be visible in process arguments.
authority=${PVO_BACKUP_DATABASE_URL#*://}
authority=${authority%%[/?#]*}
if [[ "$authority" == *:*@* || ${PVO_BACKUP_DATABASE_URL,,} =~ (^|[?\&[:space:]])password[[:space:]]*= ]]; then
    printf 'Use libpq authentication settings instead of a password in the backup URL.\n' >&2
    exit 2
fi
for cmd in pg_dump age sha256sum mktemp; do command -v "$cmd" >/dev/null; done
mkdir -p "$PVO_BACKUP_DIR"
name="pvo-$(date -u +%Y%m%dT%H%M%SZ)-$$.dump.age"
file="$PVO_BACKUP_DIR/$name"
tmp=$(mktemp "$PVO_BACKUP_DIR/.pvo-backup.XXXXXXXX")
checksum_tmp=
trap 'rm -f -- "$tmp"; if [[ -n "$checksum_tmp" ]]; then rm -f -- "$checksum_tmp"; fi' EXIT
# Supply authentication separately through libpq, for example with PGPASSFILE.
pg_dump --dbname="$PVO_BACKUP_DATABASE_URL" --format=custom --no-password | age -r "$PVO_AGE_RECIPIENT" > "$tmp"
test -s "$tmp"

# Prepare the checksum before publishing the archive. A backup is complete when both files exist.
checksum_tmp=$(mktemp "$PVO_BACKUP_DIR/.pvo-checksum.XXXXXXXX")
checksum=$(sha256sum < "$tmp")
printf '%s  %s\n' "${checksum%% *}" "$name" > "$checksum_tmp"

# Neither link overwrites an existing file. Remove our archive if the sidecar cannot be published.
ln -T -- "$tmp" "$file"
if ! ln -T -- "$checksum_tmp" "$file.sha256"; then
    rm -f -- "$file"
    printf 'Backup checksum could not be published.\n' >&2
    exit 1
fi
printf 'Encrypted backup created; restoration and independent storage not verified.\n'
