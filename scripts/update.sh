#!/usr/bin/env bash
# Run from an approved project checkout. All data stays local.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
case "${1:-}" in
 --dry-run) echo "Plan: validate Compose, build, pause app, back up files and database, migrate, install missing labels, restart, verify."
    if [[ -f .env ]];then docker compose config --quiet;fi
    exit 0 ;;
 --help|-h) echo "Usage: bash scripts/update.sh [--dry-run]"; exit 0 ;;
 "") ;;
 *) echo "Unknown option" >&2; exit 2 ;;
esac
command -v flock >/dev/null
mkdir -p backups
chmod 700 backups
exec 9>backups/update.lock
flock -n 9 || { echo "An update is already running." >&2;exit 1; }
docker compose config --quiet
app=$(docker compose ps -q tonkago)
[[ -n "$app" ]] || { echo "Start the existing installation before updating." >&2;exit 1; }
# Build before taking the site offline. The running container retains the old image.
backup=$(mktemp -d "backups/$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
docker inspect --format '{{.Image}}' "$app" > "$backup/image"
git rev-parse HEAD >"$backup/checkout" 2>/dev/null || echo unversioned >"$backup/checkout"
docker compose build tonkago
phase=backup
recover() {
  case $phase in
   backup) docker compose start tonkago || true ;;
   *) docker compose stop tonkago || true
      echo "Update incomplete. Review the error and restore matching data and code before restarting. Backup: $backup" >&2 ;;
  esac
}
trap recover ERR
docker compose stop tonkago
docker compose exec -T postgres pg_dump -Fc -U tonkago tonkago >"$backup/database.dump"
docker compose exec -T postgres pg_restore --list <"$backup/database.dump" >/dev/null
docker cp "$app:/data/." - >"$backup/files.tar"
tar -tf "$backup/files.tar" >/dev/null
(cd "$backup" && sha256sum database.dump files.tar >SHA256SUMS)
phase=migration
docker compose run --rm --no-deps -T tonkago migrate up
docker compose run --rm --no-deps -T tonkago translations install
docker compose up -d --no-deps tonkago
ready() {
 for _ in $(seq 1 45);do
   if docker compose exec -T tonkago curl -fsS http://localhost:8080/readyz >/dev/null 2>&1;then return 0;fi
   sleep 2
 done
 return 1
}
ready
trap - ERR
echo "Update complete. Keep the private backup in $backup."
