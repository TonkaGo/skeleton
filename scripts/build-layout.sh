#!/usr/bin/env bash
# Builds the frontend layouts (Vite) and installs the result into the
# static dir the core serves under /static/ (TONKAGO_STATIC_DIR, default
# <data>/static — in Docker the /data volume; locally skeleton/var/static).
#
#   bash scripts/build-layout.sh            # build + install
#   TONKAGO_STATIC_DIR=/data/static bash scripts/build-layout.sh
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR="$(cd "$SCRIPT_DIR/../frontend" && pwd)"

if command -v bun >/dev/null 2>&1; then
  (cd "$FRONTEND_DIR" && bun install && bun run build:layout)
elif command -v npm >/dev/null 2>&1; then
  (cd "$FRONTEND_DIR" && npm install && npm run build:layout)
else
  echo "ERROR: bun or npm is required to build the layouts." >&2
  exit 1
fi

STATIC_DIR="${TONKAGO_STATIC_DIR:-$SCRIPT_DIR/../var/static}"
mkdir -p "$STATIC_DIR"
# Build output (hashed assets + the Vite manifest) replaces the previous one.
rm -rf "$STATIC_DIR/assets" "$STATIC_DIR/.vite"
cp -R "$FRONTEND_DIR/dist/." "$STATIC_DIR/"
cp "$FRONTEND_DIR/dist/.vite/manifest.json" "$STATIC_DIR/manifest.json"
echo "layout assets installed: $STATIC_DIR"
