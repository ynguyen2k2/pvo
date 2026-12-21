#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
script=${1:-"$root/infra/scripts/backup-dev.sh"}
tmp=$(mktemp -d)
trap '
    if [[ -n "$tmp" && -d "$tmp" ]]; then
        rm -f -- "$tmp"/{bin,output}/*
        rmdir -- "$tmp/bin" "$tmp/output" "$tmp"
    fi
' EXIT
mkdir "$tmp/bin" "$tmp/output"
export PVO_BACKUP_DIR="$tmp/output"
export PVO_BACKUP_DATABASE_URL='postgres://synthetic@127.0.0.1/fixture'
export PVO_AGE_RECIPIENT='synthetic'
export ACTUAL_LN
ACTUAL_LN=$(command -v ln)
export ACTUAL_SHA
ACTUAL_SHA=$(command -v sha256sum)
export PATH="$tmp/bin:$PATH"
cat > "$tmp/bin/pg_dump" <<'FIXTURE'
#!/usr/bin/env bash
printf 'synthetic dump bytes'
FIXTURE
cat > "$tmp/bin/age" <<'FIXTURE'
#!/usr/bin/env bash
cat
FIXTURE
cat > "$tmp/bin/sha256sum" <<'FIXTURE'
#!/usr/bin/env bash
if [[ "${PVO_TEST_DIGEST_FAIL:-}" == 1 ]]; then exit 7; fi
exec "$ACTUAL_SHA" "$@"
FIXTURE
cat > "$tmp/bin/ln" <<'FIXTURE'
#!/usr/bin/env bash
if [[ "${PVO_TEST_LINK_FAIL:-}" == 1 && "${!#}" == *.sha256 ]]; then exit 8; fi
exec "$ACTUAL_LN" "$@"
FIXTURE
chmod +x "$tmp/bin/"*
shopt -s nullglob dotglob

for failure in digest link; do
    if [[ "$failure" == digest ]]; then
        export PVO_TEST_DIGEST_FAIL=1 PVO_TEST_LINK_FAIL=0
    else
        export PVO_TEST_DIGEST_FAIL=0 PVO_TEST_LINK_FAIL=1
    fi
    if bash "$script"; then
        printf 'Unexpected success after %s failure\n' "$failure" >&2
        exit 1
    fi
    files=("$tmp/output/"*)
    [[ ${#files[@]} == 0 ]]
    printf 'No backup artifacts left after %s failure.\n' "$failure"
done

unset PVO_TEST_DIGEST_FAIL PVO_TEST_LINK_FAIL
bash "$script"
files=("$tmp/output/"*)
[[ ${#files[@]} == 2 ]]
(cd "$tmp/output" && sha256sum --check -- *.sha256)
