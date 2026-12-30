#!/usr/bin/env bash
# Restore database (+ optional uploads) from an archive produced by archive-snapshot.sh.
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
COMPOSE_FILE="${ROOT}/compose.yaml"

ARCHIVE="${ARCHIVE:-}"
if [[ -z "${ARCHIVE}" || ! -f "${ARCHIVE}" ]]; then
  echo "Usage: ARCHIVE=/path/to/sri-renuka-dairy_TIMESTAMP.tar.gz $0"
  echo "   or: make archive-restore ARCHIVE=..."
  exit 1
fi

if [[ "${CONFIRM_RESTORE:-}" != "yes" ]]; then
  echo "This REPLACES the current database with the snapshot."
  echo "Set CONFIRM_RESTORE=yes to continue."
  exit 1
fi

DB_USER="${DB_USER:-dfms}"
DB_NAME="${DB_NAME:-dairy_management}"
DB_PASSWORD="${DB_PASSWORD:-dfms-local}"

BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/dfms-restore.XXXX")"
trap 'rm -rf "${BUILD_DIR}"' EXIT

tar -xzf "${ARCHIVE}" -C "${BUILD_DIR}"
SNAP="${BUILD_DIR}/snapshot"
if [[ ! -f "${SNAP}/database.sql" ]]; then
  echo "Invalid archive: missing snapshot/database.sql"
  exit 1
fi

if ! docker compose -f "${COMPOSE_FILE}" ps postgres 2>/dev/null | grep -qE 'running|healthy'; then
  echo "Start Docker first: make docker-up"
  exit 1
fi

echo "==> Terminating connections and recreating schema data"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d postgres -v ON_ERROR_STOP=1 -c \
  "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '${DB_NAME}' AND pid <> pg_backend_pid();" \
  >/dev/null || true

docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d postgres -v ON_ERROR_STOP=1 -c "DROP DATABASE IF EXISTS ${DB_NAME};"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d postgres -v ON_ERROR_STOP=1 -c "CREATE DATABASE ${DB_NAME};"

echo "==> Restoring SQL"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d "${DB_NAME}" -v ON_ERROR_STOP=1 < "${SNAP}/database.sql"

if [[ -d "${SNAP}/uploads" ]] && command -v aws >/dev/null 2>&1; then
  echo "==> Restoring uploads to S3 (SeaweedFS)"
  AWS_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID:-renuka_access}" \
  AWS_SECRET_ACCESS_KEY="${S3_SECRET_ACCESS_KEY:-renuka_secret}" \
    aws s3 sync "${SNAP}/uploads/" "s3://${S3_BUCKET:-renuka-uploads}/" \
      --endpoint-url "${S3_ENDPOINT:-http://127.0.0.1:8333}" --no-progress || true
fi

docker compose -f "${COMPOSE_FILE}" restart api >/dev/null
echo "Restore complete. Restart web if needed (make dev)."