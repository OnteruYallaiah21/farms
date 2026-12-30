#!/usr/bin/env bash
# Bootstrap Sri Renuka DFMS: Docker stack, migrations, seed, web npm install.
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
API="${ROOT}/sri-renuka-dairy-api"
WEB="${ROOT}/sri-renuka-dairy-web"
SERVE=0

if [[ "${1:-}" == "--serve" ]]; then
  SERVE=1
fi

need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing required command: $1"
    exit 1
  fi
}

echo "==> Checking prerequisites"
need docker
need node
need npm
need openssl
need make

if ! docker info >/dev/null 2>&1; then
  echo "Docker is not running. Start Docker Desktop and retry."
  exit 1
fi

echo "==> API: JWT keys and .env"
make -C "${API}" setup

echo "==> Docker: build and start (postgres, seaweedfs, api)"
make -C "${API}" docker-up-build

echo "==> Waiting for API health on http://127.0.0.1:8081/health/ready"
for _ in $(seq 1 60); do
  if curl -sf "http://127.0.0.1:8081/health/ready" >/dev/null 2>&1; then
    break
  fi
  sleep 2
done
if ! curl -sf "http://127.0.0.1:8081/health/ready" >/dev/null 2>&1; then
  echo "API did not become healthy in time. Check: docker compose -f ${API}/compose.yaml logs api"
  exit 1
fi

echo "==> Database migrations"
make -C "${API}" docker-migrate

echo "==> Seed users and farm (SEED_DEMO=0 SEED_BULK=0)"
make -C "${API}" docker-seed

echo "==> Restart API after seed"
docker compose -f "${API}/compose.yaml" restart api
sleep 3

echo "==> Web: npm install and .env.local"
if [[ ! -f "${WEB}/.env.local" ]]; then
  if [[ -f "${WEB}/.env.example" ]]; then
    cp "${WEB}/.env.example" "${WEB}/.env.local"
  else
    printf '%s\n' 'API_BASE_URL=http://127.0.0.1:8081' > "${WEB}/.env.local"
  fi
  echo "Created ${WEB}/.env.local"
fi
(cd "${WEB}" && npm install)

echo "==> Smoke test API login"
HTTP_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:8081/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"support@rdairyfarms.com","password":"Welcome@8"}')"
if [[ "${HTTP_CODE}" != "200" ]]; then
  echo "Warning: admin login returned HTTP ${HTTP_CODE} — try: make docker-seed"
else
  echo "Admin login OK"
fi

echo ""
echo "=============================================="
echo " Bootstrap complete"
echo "=============================================="
echo "  API:     http://127.0.0.1:8081/health/ready"
echo "  Web:     http://127.0.0.1:3000"
echo "  Login:   http://127.0.0.1:3000/login"
echo "  Admin:   support@rdairyfarms.com / Welcome@8"
echo "  Super:   operator@sri-renuka.local / Operator123!"
echo ""
echo "  Start web:  cd ${ROOT} && make web-dev"
echo "  Friend URL: make devtunnels (see scripts/FRIEND-DEMO.md)"
echo "  Full guide: docs/RUNBOOK.md"
echo "=============================================="

if [[ "${SERVE}" -eq 1 ]]; then
  echo "==> Starting Next.js (Ctrl+C to stop)"
  exec make -C "${WEB}" dev
fi