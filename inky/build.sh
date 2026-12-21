#!/bin/sh
# Use Foundation Inky v2.0.0-beta.11 from PATH or set INKY_BIN.
set -eu
cd "$(dirname "$0")/.."
out=templates/site/emails
mkdir -p "$out"
tmp=$(mktemp "$out/.dispatch.XXXXXX")
trap 'rm -f "$tmp"' EXIT
"${INKY_BIN:-inky}" build inky/dispatch.html --hybrid --bulletproof-buttons -o "$tmp"
test -s "$tmp"
chmod 644 "$tmp"
mv "$tmp" "$out/dispatch.inky.html"
