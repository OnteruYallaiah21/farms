#!/usr/bin/env bash
# Microsoft Dev Tunnels — share local dev with friends (anonymous access).
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
ENV_FILE="${ROOT}/scripts/devtunnel.env"
if [[ -f "${ENV_FILE}" ]]; then
  # shellcheck disable=SC1090
  set -a && source "${ENV_FILE}" && set +a
fi

TUNNEL_ID="${DEVTUNNEL_ID:-new-book-cf7h7kf.usw3}"
WEB_PORT="${DEVTUNNEL_WEB_PORT:-3000}"

if ! command -v devtunnel >/dev/null 2>&1; then
  echo "Install: brew install --cask devtunnel"
  exit 1
fi

if ! devtunnel user show >/dev/null 2>&1; then
  echo "Sign in first: devtunnel user login -g"
  exit 1
fi

if ! devtunnel show "${TUNNEL_ID}" >/dev/null 2>&1; then
  echo "Tunnel not in your account: ${TUNNEL_ID}"
  echo "Run: devtunnel list"
  echo "Set DEVTUNNEL_ID in scripts/devtunnel.env (tunnel ID, not the w7psvmpv hostname)."
  exit 1
fi

if ! lsof -i ":${WEB_PORT}" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Start web: cd sri-renuka-dairy-web && npm run dev"
  exit 1
fi

if ! devtunnel port show "${TUNNEL_ID}" -p "${WEB_PORT}" >/dev/null 2>&1; then
  echo "Port ${WEB_PORT} missing on tunnel — creating…"
  devtunnel port create "${TUNNEL_ID}" -p "${WEB_PORT}" --protocol auto
fi

echo "=== Send your friend this link ==="
if [[ -n "${FRIEND_WEB_URL:-}" ]]; then
  echo "  ${FRIEND_WEB_URL}"
else
  devtunnel show "${TUNNEL_ID}" | grep -E 'https://.*devtunnels.ms' || true
fi
echo ""
echo "Connecting tunnel ${TUNNEL_ID} → localhost:${WEB_PORT}"
echo "Keep this terminal open. Ctrl+C to stop."
echo ""

# Use `connect` for an existing tunnel. `host <id> -p …` can fail with batch port errors.
exec devtunnel connect "${TUNNEL_ID}"