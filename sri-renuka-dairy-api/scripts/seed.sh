#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# Keep compose/docker env (e.g. DB_HOST=postgres) when .env is mounted from the host.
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

ADMIN_HASH="$("$GO" run ./scripts/hashpw.go 'Welcome@8')"
OPERATOR_HASH="$("$GO" run ./scripts/hashpw.go 'Operator123!')"
WORKER_HASH="$("$GO" run ./scripts/hashpw.go 'Worker123!')"

PGHOST="${DB_HOST:-127.0.0.1}"
PGPORT="${DB_PORT:-5433}"
PGUSER="${DB_USER:-dfms}"
export PGPASSWORD="${DB_PASSWORD:-}"

psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${DB_NAME:-dairy_management}" <<SQL
INSERT INTO farms (id, name, code, timezone, status, created_at, version)
VALUES ('11111111-1111-1111-1111-111111111111', 'Sri Renuka Dairy', 'SRD', 'Asia/Kolkata', 'ACTIVE', NOW(), 1)
ON CONFLICT (id) DO NOTHING;

INSERT INTO users (id, farm_id, username, email, password_hash, display_name, status, must_change_password, created_at, version)
VALUES
  ('22222222-2222-2222-2222-222222222221', '11111111-1111-1111-1111-111111111111', 'admin', 'support@rdairyfarms.com', '${ADMIN_HASH}', 'Farm Admin', 'ACTIVE', FALSE, NOW(), 1),
  ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111', 'operator', 'operator@sri-renuka.local', '${OPERATOR_HASH}', 'Farm Supervisor', 'ACTIVE', FALSE, NOW(), 1),
  ('22222222-2222-2222-2222-222222222223', '11111111-1111-1111-1111-111111111111', 'worker', 'worker@sri-renuka.local', '${WORKER_HASH}', 'Dairy staff', 'ACTIVE', FALSE, NOW(), 1)
ON CONFLICT (username) DO NOTHING;

UPDATE users
SET display_name = 'Dairy staff'
WHERE username = 'worker' AND display_name IS DISTINCT FROM 'Dairy staff';

UPDATE users
SET email = 'support@rdairyfarms.com',
    password_hash = '${ADMIN_HASH}',
    must_change_password = FALSE,
    display_name = COALESCE(NULLIF(display_name, ''), 'Farm Admin')
WHERE username = 'admin';

INSERT INTO user_roles (user_id, role_id) VALUES
  ('22222222-2222-2222-2222-222222222221', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1'),
  ('22222222-2222-2222-2222-222222222222', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2'),
  ('22222222-2222-2222-2222-222222222223', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3')
ON CONFLICT DO NOTHING;

INSERT INTO user_farm_memberships (user_id, farm_id) VALUES
  ('22222222-2222-2222-2222-222222222221', '11111111-1111-1111-1111-111111111111'),
  ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111'),
  ('22222222-2222-2222-2222-222222222223', '11111111-1111-1111-1111-111111111111')
ON CONFLICT DO NOTHING;

INSERT INTO sheds (id, farm_id, name, kind, status, created_at) VALUES
  ('33333333-3333-3333-3333-333333333331', '11111111-1111-1111-1111-111111111111', 'Isolation pen 1', 'PEN', 'ACTIVE', NOW()),
  ('33333333-3333-3333-3333-333333333332', '11111111-1111-1111-1111-111111111111', 'Main shed', 'SHED', 'ACTIVE', NOW())
ON CONFLICT (id) DO NOTHING;
SQL

if [ "${SEED_DEMO:-0}" = "1" ]; then
  psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${DB_NAME:-dairy_management}" -f "$ROOT/database/seeds/demo_farm.sql"
fi

if [ "${SEED_BULK:-0}" = "1" ]; then
  ./scripts/seed_bulk.sh
fi

echo "Seeded local farm and users (SEED_DEMO=${SEED_DEMO:-0}, SEED_BULK=${SEED_BULK:-0})"
