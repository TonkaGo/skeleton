#!/usr/bin/env bash
# Create an editable showcase without replacing existing documents.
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
IMAGE=$(mktemp)
trap 'rm -f "$JAR" "$IMAGE"' EXIT

LOGIN=$(printf '{"username":%s,"password":%s}' \
  "$(printf '%s' "$USER" | python3 -c 'import json,sys; print(json.dumps(sys.stdin.read()))')" \
  "$(printf '%s' "$PASSWORD" | python3 -c 'import json,sys; print(json.dumps(sys.stdin.read()))')")
SESSION=$(curl -fsS -c "$JAR" -H 'Content-Type: application/json' -d "$LOGIN" "$API/auth/login")
CSRF=$(printf '%s' "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["csrf_token"])')

EXISTING=$(curl -fsS -b "$JAR" "$API/documents" | python3 -c 'import json,sys; keys={row.get("key") for row in json.load(sys.stdin)}; print("editables-demo" in keys or "editables-demo-snippet" in keys)')
if [ "$EXISTING" = "True" ]; then
  echo "Ein Editable-Demo-Dokument existiert bereits; es wird nichts verändert." >&2
  exit 1
fi

python3 - "$IMAGE" <<'PY'
import struct
import sys
import zlib

width, height = 640, 280
def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))
rows = []
for y in range(height):
    row = bytearray([0])
    for x in range(width):
        color = (237, 225, 208)
        if (x - 470) ** 2 + (y - 75) ** 2 < 35 ** 2:
            color = (215, 146, 72)
        if y > 235 - abs(x - 190) * 0.6:
            color = (150, 117, 88)
        if y > 280 - abs(x - 430) * 0.5:
            color = (110, 69, 34)
        row.extend(color)
    rows.append(row)
with open(sys.argv[1], "wb") as image:
    image.write(b"\x89PNG\r\n\x1a\n")
    image.write(chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)))
    image.write(chunk(b"IDAT", zlib.compress(b"".join(rows))))
    image.write(chunk(b"IEND", b""))
PY
curl -fsS -o /dev/null -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"name":"editables_demo","width":640,"height":280,"mode":"fit","format":"png","quality":85,"pipeline_only":true}' \
  "$API/thumbnails"
ASSET=$(curl -fsS -b "$JAR" -H "X-CSRF-Token: $CSRF" \
  -F "file=@$IMAGE;filename=editables-demo.png;type=image/png" "$API/assets/upload")
ASSET_ID=$(printf '%s' "$ASSET" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

SNIPPET=$(curl -fsS -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "{\"site_id\":$SITE_ID,\"key\":\"editables-demo-snippet\",\"type\":\"snippet\",\"template\":\"site/pages/embedded-editables-snippet.html\",\"language\":\"de\"}" \
  "$API/documents")
SNIPPET_ID=$(printf '%s' "$SNIPPET" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')
curl -fsS -o /dev/null -b "$JAR" -X PUT -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"template":"site/pages/embedded-editables-snippet.html","seo_title":"Editable-Demo-Snippet","nav_name":"Editable-Demo-Snippet"}' \
  "$API/documents/$SNIPPET_ID/settings"
curl -fsS -o /dev/null -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"editables":[{"name":"heading","type":"input","data":{"text":"Eingebetteter Inhalt"}},{"name":"body","type":"textarea","data":{"text":"Dieses Snippet ist ein separates, wiederverwendbares Dokument."}}]}' \
  "$API/documents/$SNIPPET_ID/publish"

CREATED=$(curl -fsS -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "{\"site_id\":$SITE_ID,\"key\":\"editables-demo\",\"type\":\"page\",\"template\":\"site/pages/editables-demo.html\",\"language\":\"de\"}" \
  "$API/documents")
ID=$(printf '%s' "$CREATED" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

curl -fsS -o /dev/null -b "$JAR" -X PUT -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"template":"site/pages/editables-demo.html","seo_title":"Editable-Testseite","nav_name":"Editable-Testseite"}' \
  "$API/documents/$ID/settings"

PAYLOAD=$(cat <<JSON
{"editables":[
  {"name":"demo_input","type":"input","data":{"text":"Eine bearbeitbare Überschrift"}},
  {"name":"demo_textarea","type":"textarea","data":{"text":"Eine Zeile Text.\nUnd eine weitere Zeile."}},
  {"name":"demo_wysiwyg","type":"wysiwyg","data":{"text":"<p>Text mit <strong>Fettdruck</strong> und <em>Kursivschrift</em>.</p>"}},
  {"name":"demo_link","type":"link","data":{"label":"Beispiellink","target":"https://example.com"}},
  {"name":"demo_image","type":"image","data":{"asset_id":"$ASSET_ID","alt":"Abstrakte Landschaft"}},
  {"name":"demo_select","type":"select","data":{"text":"light"}},
  {"name":"demo_pdf","type":"core/pdf","data":{"asset_id":""}},
  {"name":"demo_video","type":"core/video","data":{"asset_id":""}},
  {"name":"demo_snippet","type":"core/snippet","data":{"document_id":"$SNIPPET_ID"}},
  {"name":"demo_relation","type":"core/relation","data":{"value":null}},
  {"name":"demo_relations","type":"core/relations","data":{"values":[]}},
  {"name":"demo_checkbox","type":"core/checkbox","data":{"checked":true}},
  {"name":"demo_multiselect","type":"core/multiselect","data":{"values":["coffee","tea"]}},
  {"name":"demo_numeric","type":"core/numeric","data":{"value":12.5}},
  {"name":"demo_date","type":"core/date","data":{"value":"2024-02-29"}},
  {"name":"demo_table","type":"core/table","data":{"data":[["Getränk","Preis"],["Kaffee","4.50"]]}},
  {"name":"demo_sections","type":"core/block","data":{"items":["demo1"]}},
  {"name":"demo_sections:demo1.heading","type":"input","data":{"text":"Ein wiederholbarer Abschnitt"}},
  {"name":"demo_sections:demo1.text","type":"textarea","data":{"text":"Dieser Abschnitt kann im Studio hinzugefügt, verschoben und entfernt werden."}},
  {"name":"areas:demo","type":"block","data":{"bricks":[]}}
]}
JSON
)
curl -fsS -o /dev/null -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d "$PAYLOAD" "$API/documents/$ID/publish"

printf 'Editable-Testseite angelegt (Dokument %s, Snippet %s).\nStudio: %s/admin/documents/%s\nDie öffentliche URL hängt von Site-Startseite und Domain ab.\n' "$ID" "$SNIPPET_ID" "$BASE" "$ID"
