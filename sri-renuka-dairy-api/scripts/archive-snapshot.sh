#!/usr/bin/env bash
# Create a local .tar.gz archive: SQL dump + optional uploads + manifest (all farm data).
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
REPO_ROOT="$(CDPATH= cd -- "${ROOT}/.." && pwd)"
COMPOSE_FILE="${ROOT}/compose.yaml"
ARCHIVE_ROOT="${ARCHIVE_DIR:-${REPO_ROOT}/archives}"

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/dfms-archive-${STAMP}.XXXX")"
SNAP_DIR="${BUILD_DIR}/snapshot"
mkdir -p "${SNAP_DIR}" "${ARCHIVE_ROOT}"

DB_USER="${DB_USER:-dfms}"
DB_NAME="${DB_NAME:-dairy_management}"
DB_PASSWORD="${DB_PASSWORD:-dfms-local}"
S3_ENDPOINT="${S3_ENDPOINT:-http://127.0.0.1:8333}"
S3_BUCKET="${S3_BUCKET:-renuka-uploads}"
S3_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID:-renuka_access}"
S3_SECRET_ACCESS_KEY="${S3_SECRET_ACCESS_KEY:-renuka_secret}"

cleanup() {
  rm -rf "${BUILD_DIR}"
}
trap cleanup EXIT

if ! docker compose -f "${COMPOSE_FILE}" ps postgres 2>/dev/null | grep -qE 'running|healthy'; then
  echo "Postgres container is not running. Start stack: make docker-up"
  exit 1
fi

echo "==> SQL dump"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  pg_dump -U "${DB_USER}" -d "${DB_NAME}" --no-owner --no-acl --format=plain \
  > "${SNAP_DIR}/database.sql"

echo "==> Table row counts"
COUNTS_FILE="${SNAP_DIR}/table-counts.tsv"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d "${DB_NAME}" -At -F $'\t' -c \
  "SELECT relname, n_live_tup::bigint FROM pg_stat_user_tables ORDER BY relname;" \
  > "${COUNTS_FILE}"

echo "==> Farm summary"
docker compose -f "${COMPOSE_FILE}" exec -T -e PGPASSWORD="${DB_PASSWORD}" postgres \
  psql -U "${DB_USER}" -d "${DB_NAME}" -At -F $'\t' -c \
  "SELECT id, name, code, timezone, status FROM farms LIMIT 5;" \
  > "${SNAP_DIR}/farms.tsv" || true

UPLOADS_INCLUDED=false
if command -v aws >/dev/null 2>&1; then
  if curl -sf "${S3_ENDPOINT}/" >/dev/null 2>&1; then
    echo "==> Upload objects (S3 / SeaweedFS)"
    mkdir -p "${SNAP_DIR}/uploads"
    if AWS_ACCESS_KEY_ID="${S3_ACCESS_KEY_ID}" AWS_SECRET_ACCESS_KEY="${S3_SECRET_ACCESS_KEY}" \
      aws s3 sync "s3://${S3_BUCKET}/" "${SNAP_DIR}/uploads/" \
        --endpoint-url "${S3_ENDPOINT}" --no-progress 2>/dev/null; then
      UPLOADS_INCLUDED=true
    else
      echo "    (skipped — bucket empty or sync failed)"
    fi
  fi
elif [[ -d "${ROOT}/tmp/uploads" ]]; then
  echo "==> Local upload folder"
  cp -R "${ROOT}/tmp/uploads" "${SNAP_DIR}/uploads"
  UPLOADS_INCLUDED=true
fi

GIT_SHA="$(git -C "${REPO_ROOT}" rev-parse --short HEAD 2>/dev/null || echo unknown)"
CREATED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
UPLOADS_JSON="false"
if [[ "${UPLOADS_INCLUDED}" == true ]]; then
  UPLOADS_JSON="true"
fi

SNAP_DIR="${SNAP_DIR}" CREATED_AT="${CREATED_AT}" GIT_SHA="${GIT_SHA}" DB_NAME="${DB_NAME}" UPLOADS_JSON="${UPLOADS_JSON}" \
  python3 - <<'PY'
import json
import os
from pathlib import Path

snap = Path(os.environ["SNAP_DIR"])
counts = {}
for line in (snap / "table-counts.tsv").read_text().splitlines():
    if not line.strip():
        continue
    name, n = line.split("\t", 1)
    counts[name] = int(n)

uploads_ok = os.environ.get("UPLOADS_JSON") == "true"
manifest = {
    "format": "sri-renuka-dairy-archive",
    "version": 1,
    "created_at": os.environ["CREATED_AT"],
    "git_commit": os.environ["GIT_SHA"],
    "database": {"name": os.environ["DB_NAME"], "dump_file": "database.sql"},
    "table_row_counts": counts,
    "uploads_included": uploads_ok,
    "uploads_path": "uploads/" if uploads_ok else None,
    "restore": "CONFIRM_RESTORE=yes make archive-restore ARCHIVE=<this-file.tar.gz>",
}
(snap / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
PY

cat > "${SNAP_DIR}/README.txt" <<EOF
Sri Renuka Dairy — local data snapshot (${STAMP})

Contents:
  manifest.json   — metadata and row counts
  database.sql    — PostgreSQL plain dump (all application tables)
  uploads/        — bill receipts and herd report files (if present)
  table-counts.tsv, farms.tsv

Restore (see docs/ARCHIVE.md):
  make archive-restore ARCHIVE=${ARCHIVE_ROOT}/sri-renuka-dairy_${STAMP}.tar.gz
EOF

ARCHIVE_FILE="${ARCHIVE_ROOT}/sri-renuka-dairy_${STAMP}.tar.gz"
tar -czf "${ARCHIVE_FILE}" -C "${BUILD_DIR}" snapshot

echo ""
echo "Archive created:"
echo "  ${ARCHIVE_FILE}"
echo "Size: $(du -h "${ARCHIVE_FILE}" | awk '{print $1}')"
echo "Uploads in archive: ${UPLOADS_INCLUDED}"