#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

_preserve_DB_HOST="${DB_HOST-}"
_preserve_DB_PORT="${DB_PORT-}"
_preserve_DB_PASSWORD="${DB_PASSWORD-}"
if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi
if [ -n "$_preserve_DB_HOST" ]; then DB_HOST="$_preserve_DB_HOST"; fi
if [ -n "$_preserve_DB_PORT" ]; then DB_PORT="$_preserve_DB_PORT"; fi
if [ -n "$_preserve_DB_PASSWORD" ]; then DB_PASSWORD="$_preserve_DB_PASSWORD"; fi

PGHOST="${DB_HOST:-127.0.0.1}"
PGPORT="${DB_PORT:-5433}"
PGUSER="${DB_USER:-dfms}"
export PGPASSWORD="${DB_PASSWORD:-}"
FARM_ID="${FARM_ID:-11111111-1111-1111-1111-111111111111}"

psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${DB_NAME:-dairy_management}" \
  -v "farm_id=$FARM_ID" \
  -f "$ROOT/database/seeds/purge_operational_data.sql"

echo "Purged operational and demo animal data for farm ${FARM_ID} (users and sheds kept)."