#!/usr/bin/env bash
# Create a separate page and snippet to exercise local video and snippet editables.
set -euo pipefail

BASE="${TONKAGO_BASE:-http://127.0.0.1:8080}"
API="$BASE/admin/api/v1"
USER="${TONKAGO_USER:-admin}"
PASSWORD="${TONKAGO_PASSWORD:?TONKAGO_PASSWORD fehlt}"
SITE_ID="${TONKAGO_SITE_ID:-1}"
case "$SITE_ID" in
  ''|*[!0-9]*) echo "TONKAGO_SITE_ID muss eine Zahl sein" >&2; exit 1 ;;
esac
JAR=$(mktemp)
trap 'rm -f "$JAR"' EXIT

LOGIN=$(printf '{"username":%s,"password":%s}' \
  "$(printf '%s' "$USER" | python3 -c 'import json,sys; print(json.dumps(sys.stdin.read()))')" \
  "$(printf '%s' "$PASSWORD" | python3 -c 'import json,sys; print(json.dumps(sys.stdin.read()))')")
SESSION=$(curl -fsS -c "$JAR" -H 'Content-Type: application/json' -d "$LOGIN" "$API/auth/login")
CSRF=$(printf '%s' "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["csrf_token"])')

EXISTING=$(curl -fsS -b "$JAR" "$API/documents" | python3 -c 'import json,sys; keys={row.get("key") for row in json.load(sys.stdin)}; print("embedded-editables-demo" in keys or "embedded-editables-snippet" in keys)')
if [ "$EXISTING" = "True" ]; then
  echo "Ein Demo-Dokument existiert bereits; es wird nichts verändert." >&2
  exit 1
fi

SNIPPET=$(curl -fsS -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "{\"site_id\":$SITE_ID,\"key\":\"embedded-editables-snippet\",\"type\":\"snippet\",\"template\":\"site/pages/embedded-editables-snippet.html\",\"language\":\"de\"}" \
  "$API/documents")
SNIPPET_ID=$(printf '%s' "$SNIPPET" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')
curl -fsS -o /dev/null -b "$JAR" -X PUT -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"template":"site/pages/embedded-editables-snippet.html","seo_title":"Demo-Snippet","nav_name":"Demo-Snippet"}' \
  "$API/documents/$SNIPPET_ID/settings"
SNIPPET_EDITABLES=$(cat <<JSON
{"editables":[
  {"name":"heading","type":"input","data":{"text":"Eingebetteter Inhalt"}},
  {"name":"body","type":"textarea","data":{"text":"Dieses Snippet ist ein separates, wiederverwendbares Dokument."}}
]}
JSON
)
curl -fsS -o /dev/null -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "$SNIPPET_EDITABLES" "$API/documents/$SNIPPET_ID/publish"

PAGE=$(curl -fsS -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "{\"site_id\":$SITE_ID,\"key\":\"embedded-editables-demo\",\"type\":\"page\",\"template\":\"site/pages/embedded-editables-demo.html\",\"language\":\"de\"}" \
  "$API/documents")
PAGE_ID=$(printf '%s' "$PAGE" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')
curl -fsS -o /dev/null -b "$JAR" -X PUT -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"template":"site/pages/embedded-editables-demo.html","seo_title":"Video- und Snippet-Editable","nav_name":"Editable-Demo"}' \
  "$API/documents/$PAGE_ID/settings"
PAGE_EDITABLES=$(cat <<JSON
{"editables":[
  {"name":"demo_video","type":"core/video","data":{"asset_id":""}},
  {"name":"demo_snippet","type":"core/snippet","data":{"document_id":"$SNIPPET_ID"}},
  {"name":"areas:campaign","type":"block","data":{"bricks":[]}}
]}
JSON
)
curl -fsS -o /dev/null -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "$PAGE_EDITABLES" "$API/documents/$PAGE_ID/publish"

printf 'Separate Editable-Demo angelegt.\nStudio: %s/admin/documents/%s\nWähle dort für das Video ein lokales Video-Asset aus.\n' "$BASE" "$PAGE_ID"
