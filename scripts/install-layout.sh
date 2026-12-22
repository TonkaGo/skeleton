#!/bin/sh
# Install immutable chunks before atomically switching the active manifest.
set -eu
src=${1:?Missing Vite output directory}
dest=${2:?Missing static directory}
test -s "$src/.vite/manifest.json"
mkdir -p "$dest"
for item in "$src"/*; do
  cp -Rf "$item" "$dest/"
done
tmp=$(mktemp "$dest/.layout.XXXXXX")
trap 'rm -f "$tmp"' EXIT
cp "$src/.vite/manifest.json" "$tmp"
chmod 644 "$tmp"
mv "$tmp" "$dest/manifest.json"
