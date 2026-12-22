#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if command -v bun >/dev/null 2>&1; then
  (cd frontend && bun install --frozen-lockfile && bun run --bun build:layout)
else
  (cd frontend && npm install && npm run build:layout)
fi
sh scripts/install-layout.sh frontend/dist "${TONKAGO_STATIC_DIR:-var/static}"
