#!/bin/bash
# Back up and rebuild this checkout. Keep a separate backup of uploads.
# Usage: bash scripts/update.sh [--dry-run]
set -euo pipefail

DRY_RUN=0
for arg in "$@"; do
  case "$arg" in
    --dry-run) DRY_RUN=1 ;;
    --help|-h) echo "Usage: update.sh [--dry-run]"; exit 0 ;;
    *) echo "unknown argument: $arg" >&2; exit 2 ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKELETON_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
COMPOSE_FILE="$SKELETON_DIR/docker-compose.yml"
BACKUP_DIR="$SKELETON_DIR/backups"
PORT="${TONKAGO_PORT:-8080}"
if [ -f "$SKELETON_DIR/.env" ]; then
  ENV_PORT=$(grep -E '^TONKAGO_PORT=' "$SKELETON_DIR/.env" | tail -1 | cut -d= -f2 || true)
  [ -n "${ENV_PORT:-}" ] && PORT="$ENV_PORT"
fi

step() { echo ""; echo "==> $*"; }
run() {
  if [ "$DRY_RUN" = "1" ]; then
    echo "  [dry-run] $*"
  else
    echo "  $ $*"
    "$@"
  fi
}

cd "$SKELETON_DIR"

step "Backing up the database"
if [ "$DRY_RUN" = "1" ]; then
  echo "  [dry-run] would pg_dump to $BACKUP_DIR/pre-update-<timestamp>.sql.gz (keeping the newest 10)"
else
  # Dumps hold password hashes and unpublished content: owner only.
  umask 077
  mkdir -p "$BACKUP_DIR"
  chmod 700 "$BACKUP_DIR"
  TS=$(date +%Y%m%d-%H%M%S)
  docker compose -f "$COMPOSE_FILE" exec -T postgres pg_dump -U "${POSTGRES_USER:-tonkago}" -d tonkago | gzip > "$BACKUP_DIR/pre-update-$TS.sql.gz"
  chmod 600 "$BACKUP_DIR"/pre-update-*.sql.gz
  echo "  backup written: pre-update-$TS.sql.gz"
  ls -t "$BACKUP_DIR"/pre-update-*.sql.gz 2>/dev/null | tail -n +11 | xargs -r rm -f
  echo "  older backups pruned (kept newest 10)"
fi

step "Building the current project"
run docker compose -f "$COMPOSE_FILE" build tonkago

step "Starting the updated stack"
run docker compose -f "$COMPOSE_FILE" up -d --no-deps tonkago

if [ "$DRY_RUN" = "1" ]; then
  echo ""
  echo "[dry-run] would wait for http://localhost:$PORT/healthz"
  exit 0
fi

step "Waiting for the application"
for _ in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 2
done
curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null || { echo "ERROR: application did not become healthy; check: docker compose -f $COMPOSE_FILE logs tonkago" >&2; exit 1; }

step "Installing missing translations"
run docker compose -f "$COMPOSE_FILE" exec -T tonkago /app/tonkago translations install
echo "Project updated."
