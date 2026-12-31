#!/usr/bin/env bash
# Run from an approved project checkout. All data stays local.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
# Tells the dashboard how large the backups are. The application gets only these
# figures: the backups hold the whole database and stay invisible to it.
measure_backups() {
  local kilobytes=0 count=0
  if [[ -d backups ]]; then
    kilobytes=$(du -sk backups | cut -f1)
    count=$(find backups -mindepth 1 -maxdepth 1 \( -type d -o -name '*.dump' \) | wc -l)
  fi
  printf '{"bytes":%d,"count":%d,"measured_at":"%s"}\n' "$((kilobytes * 1024))" "$count" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" |
    docker compose exec -T tonkago sh -c 'umask 077; cat >/data/backups.json.tmp && mv /data/backups.json.tmp /data/backups.json'
}
case "${1:-}" in
 --dry-run) echo "Plan: validate Compose, build, show the maintenance page, pause app, back up files and database, migrate, install missing labels, restart, verify."
    if [[ -f .env ]];then docker compose config --quiet;fi
    exit 0 ;;
 --measure-backups) measure_backups; exit 0 ;;
 --help|-h) echo "Usage: bash scripts/update.sh [--dry-run | --measure-backups]"; exit 0 ;;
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
# A small container shows the maintenance page on the same port while the
# application is stopped. An update never fails because of it.
page="$(docker inspect --format '{{ index .Config.Labels "com.docker.compose.project" }}' "$app")-maintenance"
page_on() {
  docker compose run -d --rm -T --no-deps --service-ports --use-aliases --name "$page" tonkago maintenance serve >/dev/null ||
    echo "The maintenance page did not start. The update continues without it." >&2
}
page_off() {
  if docker container inspect "$page" >/dev/null 2>&1; then docker rm -f "$page" >/dev/null; fi
}
phase=backup
recover() {
  case $phase in
   backup) page_off || true
      docker compose start tonkago || true ;;
   *) docker compose stop tonkago || true
      docker container inspect "$page" >/dev/null 2>&1 || page_on
      echo "Update incomplete. Review the error and restore matching data and code before restarting. Backup: $backup" >&2
      echo "Visitors see the maintenance page. Remove it before you start the application: docker rm -f $page" >&2 ;;
  esac
}
trap recover ERR
page_off
docker compose stop tonkago
page_on
docker compose exec -T postgres pg_dump -Fc -U tonkago tonkago >"$backup/database.dump"
docker compose exec -T postgres pg_restore --list <"$backup/database.dump" >/dev/null
docker cp "$app:/data/." - >"$backup/files.tar"
tar -tf "$backup/files.tar" >/dev/null
(cd "$backup" && sha256sum database.dump files.tar >SHA256SUMS)
phase=migration
bash scripts/database.sh
docker compose run --rm --no-deps -T tonkago translations install
page_off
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
measure_backups || echo "The dashboard shows no new size of the backups. The update itself is complete." >&2
echo "Update complete. Keep the private backup in $backup."
