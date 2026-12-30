#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
mkdir -p "$ROOT/tmp/backups"

if [ -f "$ROOT/.env" ]; then
  set -a
  # shellcheck disable=SC1091
  . "$ROOT/.env"
  set +a
fi

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT="$ROOT/tmp/backups/dairy_management_${STAMP}.sql"

PGHOST="${DB_HOST:-127.0.0.1}"
PGPORT="${DB_PORT:-5433}"
PGUSER="${DB_USER:-dfms}"
export PGPASSWORD="${DB_PASSWORD:-}"

pg_dump -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${DB_NAME:-dairy_management}" > "$OUT"
echo "Backup written to $OUT"
