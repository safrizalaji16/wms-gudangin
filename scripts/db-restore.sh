#!/bin/sh
# Restore a trusted bundle into a NEW, separate database only.
set -eu
umask 077
fail() { printf 'Restore error: %s\n' "$*" >&2; exit 1; }
[ "$#" -eq 3 ] || fail 'Usage: db-restore.sh BUNDLE --confirm TARGET_DATABASE (also set RESTORE_DB).'
: "${PGHOST:?Set restore PGHOST explicitly}" "${PGPORT:?Set restore PGPORT explicitly}" "${PGUSER:?Set restore PGUSER explicitly}" "${RESTORE_DB:?Set RESTORE_DB explicitly}"
case "$RESTORE_DB" in ''|*[!a-zA-Z0-9_-]*) fail 'Target name must contain only letters, digits, underscores or hyphens.';; esac
[ "${#RESTORE_DB}" -le 63 ] || fail 'Target database name exceeds 63 bytes.'
case "$RESTORE_DB" in postgres|template0|template1) fail 'System database targets forbidden.';; esac
[ "$2" = --confirm ] && [ "$3" = "$RESTORE_DB" ] || fail 'Confirmation must exactly match RESTORE_DB.'
for tool in pg_restore createdb sha256sum; do command -v "$tool" >/dev/null || fail "Missing tool: $tool"; done
export PGCONNECT_TIMEOUT="${PGCONNECT_TIMEOUT:-10}"
[ -d "$1" ] && [ ! -L "$1" ] || fail 'Bundle must be a real directory.'
bundle=$(cd "$1" && pwd -P)
for f in database.dump source-db SHA256SUMS; do
    [ -f "$bundle/$f" ] && [ ! -L "$bundle/$f" ] || fail "Missing or unsafe bundle file: $f"
done
# Recompute only fixed file names; never follow paths supplied by a manifest.
actual=$(cd "$bundle"; sha256sum database.dump source-db)
expected=$(cat "$bundle/SHA256SUMS")
[ "$actual" = "$expected" ] || fail 'Bundle checksum mismatch; no database created.'
source_db=$(cat "$bundle/source-db")
case "$source_db" in ''|*[!a-zA-Z0-9_-]*) fail 'Invalid source database metadata.';; esac
[ "$RESTORE_DB" != "$source_db" ] || fail 'Target must differ from the backed-up database name, even on a different host.'
[ "$RESTORE_DB" != "${PGDATABASE:-}" ] || fail 'Target must not equal PGDATABASE; unset it for restore.'
pg_restore --list "$bundle/database.dump" >/dev/null
# createdb fails atomically if target exists: never drop, clean or reuse it.
createdb --no-password --maintenance-db=postgres --template=template0 -- "$RESTORE_DB"
printf 'Created fresh restore target: %s\n' "$RESTORE_DB" >&2
if ! PGDATABASE="$RESTORE_DB" pg_restore --no-password --dbname="$RESTORE_DB" --single-transaction --exit-on-error --no-owner --no-privileges "$bundle/database.dump"; then
    printf 'Restore FAILED. New target %s may remain empty; inspect it manually. No database is automatically dropped.\n' "$RESTORE_DB" >&2
    exit 1
fi
printf 'Restore OK: %s (validate application data before any cutover).\n' "$RESTORE_DB"
