#!/bin/sh
set -eu
cd "$(dirname "$0")/../frontend"
if command -v bun >/dev/null 2>&1; then
  bun install --frozen-lockfile
  bun run --bun build:email
else
  npm install
  npm run build:email
fi
