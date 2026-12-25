#!/bin/sh
# Consistent logical PostgreSQL backup. See docs/BACKUP.md.
set -eu
umask 077
fail() { printf 'Backup error: %s\n' "$*" >&2; exit 1; }
[ "$#" -eq 0 ] || fail 'No arguments accepted; configure explicit PG* environment variables.'
: "${PGHOST:?Set PGHOST explicitly}" "${PGPORT:?Set PGPORT explicitly}" "${PGUSER:?Set PGUSER explicitly}" "${PGDATABASE:?Set PGDATABASE explicitly}" "${BACKUP_DIR:?Set BACKUP_DIR explicitly}"
case "$PGDATABASE" in ''|*[!a-zA-Z0-9_-]*) fail 'Database name must contain only letters, digits, underscores or hyphens.';; esac
for tool in pg_dump pg_restore sha256sum mktemp stat; do command -v "$tool" >/dev/null || fail "Missing tool: $tool"; done
export PGCONNECT_TIMEOUT="${PGCONNECT_TIMEOUT:-10}"
[ ! -L "$BACKUP_DIR" ] || fail 'Backup directory must not be a symlink.'
mkdir -p -- "$BACKUP_DIR"
[ "$(stat -c %u "$BACKUP_DIR")" = "$(id -u)" ] || fail 'Backup directory must be owned by this user.'
[ "$(stat -c %a "$BACKUP_DIR")" = 700 ] || fail 'Backup directory must have mode 0700 (review and chmod it explicitly).'
BACKUP_DIR=$(cd "$BACKUP_DIR" && pwd -P)
work=$(mktemp -d "$BACKUP_DIR/.incomplete.XXXXXXXX")
cleanup() {
    rc=$?
    trap - EXIT
    [ -z "$work" ] || rm -rf -- "$work"
    if [ "$rc" -ne 0 ]; then printf 'Backup FAILED; no completed bundle published.\n' >&2; fi
    exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP
pg_dump --no-password --format=custom --file="$work/database.dump"
[ -s "$work/database.dump" ] || fail 'Empty dump.'
pg_restore --list "$work/database.dump" >/dev/null
printf '%s\n' "$PGDATABASE" > "$work/source-db"
(cd "$work"; sha256sum database.dump source-db > SHA256SUMS)
chmod 600 "$work/database.dump" "$work/source-db" "$work/SHA256SUMS"
final="$BACKUP_DIR/$(date -u +%Y%m%dT%H%M%SZ)-${work##*.incomplete.}"
mv -- "$work" "$final"
work=''
printf '%s\n' "$final"
printf 'Backup OK: completed bundle published.\n' >&2
