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
  echo "Set DEVTUNNEL_ID in scripts/devtunnel.env (tunnel ID, not the *-3000 hostname)."
  exit 1
fi

if ! lsof -i ":${WEB_PORT}" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Start web first: cd sri-renuka-dairy-web && npm run dev"
  exit 1
fi

if ! devtunnel port show "${TUNNEL_ID}" -p "${WEB_PORT}" >/dev/null 2>&1; then
  echo "Port ${WEB_PORT} missing on tunnel — creating…"
  devtunnel port create "${TUNNEL_ID}" -p "${WEB_PORT}" --protocol auto
fi

# Friends get HTTP 403 if the tunnel is not open to anonymous clients (common with IDE port-forward URLs).
if ! devtunnel show "${TUNNEL_ID}" -j | grep -q '"type": "Anonymous"'; then
  echo "Enabling anonymous access (required for friends without a Microsoft account)…"
  devtunnel access create "${TUNNEL_ID}" --anonymous
fi

PUBLIC_URL=""
if command -v jq >/dev/null 2>&1; then
  PUBLIC_URL="$(devtunnel show "${TUNNEL_ID}" -j | jq -r ".tunnel.ports[] | select(.portNumber==${WEB_PORT}) | .portUri" 2>/dev/null || true)"
fi
if [[ -z "${PUBLIC_URL}" ]]; then
  PUBLIC_URL="$(devtunnel show "${TUNNEL_ID}" 2>/dev/null | grep -Eo "https://[a-z0-9]+-${WEB_PORT}\.[^[:space:]]+devtunnels\.ms/?" | head -1 || true)"
fi

echo ""
echo "=== Send your friend THIS link (from your tunnel, port ${WEB_PORT}) ==="
if [[ -n "${PUBLIC_URL}" ]]; then
  echo "  ${PUBLIC_URL}"
elif [[ -n "${FRIEND_WEB_URL:-}" ]]; then
  echo "  ${FRIEND_WEB_URL}"
  echo "  (Could not read live URL — run: devtunnel show ${TUNNEL_ID})"
else
  devtunnel show "${TUNNEL_ID}" | grep -E 'https://.*devtunnels.ms' || true
fi
echo ""
echo "Do not use a random *-3000.devtunnels.ms link from the editor Ports panel"
echo "unless that tunnel has anonymous access — private tunnels return HTTP 403."
echo ""
echo "Hosting: devtunnel host ${TUNNEL_ID}  →  localhost:${WEB_PORT} (port already on tunnel; do not pass -p)"
echo "Do not use devtunnel connect — that joins as a client and fails with 404."
echo "Keep this terminal open until you see: Ready to accept connections"
echo ""

# Port ${WEB_PORT} must already exist (created above). `host -p` on an existing tunnel errors with batch port update.
exec devtunnel host "${TUNNEL_ID}"