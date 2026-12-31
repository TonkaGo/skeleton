#!/usr/bin/env bash
# Tells the dashboard how large the backups are. The application gets only these
# figures: the backups hold the whole database and stay invisible to it.
# update.sh calls this script. Run it by hand after you deleted old backups.
set -euo pipefail
cd "$(dirname "$0")/.."
kilobytes=0
count=0
if [[ -d backups ]]; then
  kilobytes=$(du -sk backups | cut -f1)
  count=$(find backups -mindepth 1 -maxdepth 1 \( -type d -o -name '*.dump' \) | wc -l)
fi
printf '{"bytes":%d,"count":%d,"measured_at":"%s"}\n' "$((kilobytes * 1024))" "$count" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" |
  docker compose exec -T tonkago sh -c 'umask 077; cat >/data/backups.json.tmp && mv /data/backups.json.tmp /data/backups.json'
