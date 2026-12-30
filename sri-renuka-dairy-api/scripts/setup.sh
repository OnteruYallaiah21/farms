#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

mkdir -p tmp/jwt tmp/backups

if [ ! -f tmp/jwt/private.pem ]; then
  openssl genrsa -out tmp/jwt/private.pem 2048
  openssl rsa -in tmp/jwt/private.pem -pubout -out tmp/jwt/public.pem
fi

if [ ! -f .env ]; then
  cp .env.example .env
fi

PARENT_PG="$ROOT/../scripts/dev/start-local-postgres.sh"
if [ -x "$PARENT_PG" ]; then
  "$PARENT_PG"
fi

PGHOST=127.0.0.1 PGPORT=5433 PGUSER=dfms psql -d postgres -tc "SELECT 1 FROM pg_database WHERE datname = 'dairy_management'" | grep -q 1 \
  || PGHOST=127.0.0.1 PGPORT=5433 PGUSER=dfms psql -d postgres -c "CREATE DATABASE dairy_management"

echo "Local API foundation is ready. Next: make migrate-up && make seed && make run"
