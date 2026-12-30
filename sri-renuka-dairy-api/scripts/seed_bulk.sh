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

GO="${GO:-}"
if [ -z "$GO" ]; then
  if [ -x "$ROOT/../.tools/go/bin/go" ]; then
    GO="$ROOT/../.tools/go/bin/go"
  elif [ -x "$ROOT/.tools/go/bin/go" ]; then
    GO="$ROOT/.tools/go/bin/go"
  else
    GO="go"
  fi
fi

PGHOST="${DB_HOST:-127.0.0.1}"
PGPORT="${DB_PORT:-5433}"
PGUSER="${DB_USER:-dfms}"
export PGPASSWORD="${DB_PASSWORD:-}"

psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${DB_NAME:-dairy_management}" -f "$ROOT/database/seeds/bulk_animals.sql"
"$GO" run ./scripts/seed_bulk_activity.go