#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi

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

"$GO" run ./cmd/migrate "${1:-up}"
