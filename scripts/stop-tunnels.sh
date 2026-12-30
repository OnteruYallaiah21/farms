#!/usr/bin/env bash
# Stop Cloudflare quick tunnels and Dev Tunnels host processes.
set -euo pipefail

pkill -f 'cloudflared tunnel' 2>/dev/null || true
pkill -f 'osx-x64-devtunnel host' 2>/dev/null || true
pkill -f 'devtunnel host' 2>/dev/null || true

echo "Stopped cloudflared / devtunnel host processes (if any were running)."
pgrep -fl cloudflared 2>/dev/null || true
pgrep -fl 'devtunnel host' 2>/dev/null || echo "No devtunnel host running."