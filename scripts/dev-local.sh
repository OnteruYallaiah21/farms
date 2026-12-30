#!/usr/bin/env bash
# Start full local stack; use the app only on http://127.0.0.1:3000 (API stays on Docker :8081).
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
API="${ROOT}/sri-renuka-dairy-api"
WEB="${ROOT}/sri-renuka-dairy-web"
WEB_PORT="${WEB_PORT:-3000}"

need() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing: $1"
    exit 1
  }
}

wait_api() {
  echo "==> Waiting for API http://127.0.0.1:8081/health/ready"
  for _ in $(seq 1 45); do
    if curl -sf "http://127.0.0.1:8081/health/ready" >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  echo "API not healthy. Logs: docker compose -f ${API}/compose.yaml logs api"
  return 1
}

ensure_web_env() {
  if [[ ! -f "${WEB}/.env.local" ]]; then
    cp "${WEB}/.env.example" "${WEB}/.env.local" 2>/dev/null || \
      printf '%s\n' 'API_BASE_URL=http://127.0.0.1:8081' > "${WEB}/.env.local"
  fi
  if ! grep -q 'API_BASE_URL=http://127.0.0.1:8081' "${WEB}/.env.local" 2>/dev/null; then
    echo "Warning: set API_BASE_URL=http://127.0.0.1:8081 in ${WEB}/.env.local"
  fi
}

full_install() {
  echo "==> First-time / full install"
  make -C "${API}" setup
  make -C "${API}" docker-up-build
  wait_api
  make -C "${API}" docker-migrate
  make -C "${API}" docker-seed
  docker compose -f "${API}/compose.yaml" restart api
  sleep 2
  ensure_web_env
  (cd "${WEB}" && npm install)
}

docker_only_up() {
  echo "==> Docker stack (postgres, seaweedfs, API :8081)"
  make -C "${API}" setup
  make -C "${API}" docker-up-build
  wait_api
}

echo "=============================================="
echo " Sri Renuka DFMS — local dev (browser :${WEB_PORT})"
echo "=============================================="

need docker
need node
need npm
docker info >/dev/null 2>&1 || {
  echo "Start Docker Desktop, then run again."
  exit 1
}

if [[ "${1:-}" == "--install" ]] || [[ ! -f "${API}/tmp/jwt/private.pem" ]] || [[ ! -d "${WEB}/node_modules" ]]; then
  full_install
else
  docker_only_up
  ensure_web_env
fi

if ! curl -sf "http://127.0.0.1:8081/health/ready" >/dev/null 2>&1; then
  echo "API still down after start."
  exit 1
fi

echo ""
echo "Services running locally:"
echo "  • PostgreSQL + file storage + API  →  Docker (API http://127.0.0.1:8081)"
echo "  • Next.js (marketing + sign-in)  →  http://127.0.0.1:${WEB_PORT}"
echo ""
echo "Open:  http://127.0.0.1:${WEB_PORT}"
echo "Login: http://127.0.0.1:${WEB_PORT}/login"
echo "       support@rdairyfarms.com / Welcome@8"
echo ""
echo "Ctrl+C stops the web server only. Docker keeps running (make docker-down to stop)."
echo "Share link: make devtunnels (second terminal, after web is up)"
echo "=============================================="
echo ""

cd "${WEB}"
exec npm run dev -- --port "${WEB_PORT}"