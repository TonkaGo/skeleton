#!/usr/bin/env bash
# Create the demo roastery page in a RUNNING tonkago instance (Referenz-CMS
# style): uploads two demo images, creates the page with the skeleton
# demo template, stores every editable and publishes it.
#
# Usage:
#   TONKAGO_BASE=http://127.0.0.1:8080 TONKAGO_USER=admin \
#     TONKAGO_PASSWORD=... bash scripts/demo-setup.sh
set -euo pipefail

BASE="${TONKAGO_BASE:-http://127.0.0.1:8080}"
API="$BASE/admin/api/v1"
USER="${TONKAGO_USER:-admin}"
PASSWORD="${TONKAGO_PASSWORD:?TONKAGO_PASSWORD fehlt}"
JAR=$(mktemp)
trap 'rm -f "$JAR"' EXIT
fail() { echo "FAIL: $1" >&2; exit 1; }
say() { echo "ok: $1"; }

# --- login ---
code=$(curl -s -o /dev/null -w "%{http_code}" -c "$JAR" -X POST "$API/auth/login" \
  -H "Content-Type: application/json" -d "{\"username\":\"$USER\",\"password\":\"$PASSWORD\"}")
[ "$code" = "200" ] || fail "login = $code"
CSRF=$(curl -s -b "$JAR" "$API/auth/me" | grep -o '"csrf_token":"[^"]*"' | cut -d'"' -f4)
[ -n "$CSRF" ] || fail "no csrf token"
say "login"

# --- demo assets: two PNGs from the core static set; a filename that
# already exists (unique path) is reused instead of failing ---
upload() {
  local file="$1" name="$2" parent="${3:-}"
  local extra=""
  if [ -n "$parent" ]; then extra="-F parent_id=$parent"; fi
  local body
  body=$(curl -s -b "$JAR" -X POST "$API/assets/upload" -H "X-CSRF-Token: $CSRF" \
    $extra -F "file=@$file;filename=$name")
  if echo "$body" | grep -q '"id"'; then
    echo "$body" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2
    return
  fi
  # Conflict or other failure: reuse the existing asset by filename.
  local list id
  list=$(curl -s -b "$JAR" "$API/assets")
  id=$(echo "$list" | python3 -c '
import json, sys
rows = json.load(sys.stdin)
name = sys.argv[1]
for row in rows:
    if row.get("filename") == name:
        print(row["id"])
        break
' "$name" || true)
  [ -n "$id" ] || fail "asset upload for $name: $body"
  echo "$id"
}
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
SKELETON_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
ASSET1=$(upload "$SKELETON_ROOT/../tonkago/static/site/web-app-manifest-192x192.png" "roesttrommel.png")
ASSET2=$(upload "$SKELETON_ROOT/../tonkago/static/site/apple-touch-icon.png" "bohne.png")
[ -n "$ASSET1" ] && [ -n "$ASSET2" ] || fail "asset upload"
say "assets: $ASSET1, $ASSET2"

# --- purge a previous demo page ---
LIST=$(curl -s -b "$JAR" "$API/documents")
DELETE_IDS=$(echo "$LIST" | python3 -c '
import json, sys
rows = json.load(sys.stdin)
for row in rows:
    if row.get("key") == "demo" and row.get("type") == "page":
        print(row["id"])
' || true)
for id in $DELETE_IDS; do
  curl -s -b "$JAR" -X DELETE "$API/documents/$id?force=true" -H "X-CSRF-Token: $CSRF" > /dev/null || true
done

# --- create the page with the skeleton demo template ---
BODY=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
  -d '{"site_id":1,"key":"demo","type":"page","template":"site/pages/demo.html","language":"de"}')
DOC_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
[ -n "${DOC_ID:-}" ] || fail "document create: $BODY"

# --- settings (template rides along like the studio form does) ---
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/documents/$DOC_ID/settings" \
  -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
  -d '{"template":"site/pages/demo.html","seo_title":"Tonka-Rösterei Demo","nav_name":"Demo"}')
[ "$code" = "200" ] || fail "settings = $code"

# --- editables payload: every base editable plus all five bricks ---
PAYLOAD=$(cat <<JSON
{"editables":[
 {"name":"kicker","type":"input","data":{"text":"Handgeröstet seit 1998"}},
 {"name":"headline","type":"input","data":{"text":"Die Tonka-Rösterei"}},
 {"name":"intro","type":"textarea","data":{"text":"Kleine Chargen, große Aromen — direkt aus der Rösttrommel."}},
 {"name":"cta_link","type":"link","data":{"target":"https://example.com/shop","label":"Zum Shop"}},
 {"name":"hero_image","type":"image","data":{"asset_id":"$ASSET1","alt":"Rösttrommel","title":"Rösttrommel"}},
 {"name":"story","type":"wysiwyg","data":{"text":"<p>Wir rösten <b>langsam</b> bei niedriger Hitze — jede Charge bekommt ihre eigene kurve im Profildiagramm.</p>"}},
 {"name":"sidebar_note","type":"textarea","data":{"text":"Abholung donnerstags, 14–18 Uhr."}},
 {"name":"card_style","type":"select","data":{"text":"dark"}},
 {"name":"areas:main","type":"block","data":{"bricks":[
   {"id":"b1","type":"headline","data":{"text":"Sorten des Monats"}},
   {"id":"b2","type":"richtext","data":{"text":"<p>Tonka-Bohne trifft <i>Ethiopien</i> — rund, süßlich, mit Vanille-Ton.</p>"}},
   {"id":"b3","type":"image","data":{"asset_id":"$ASSET2","caption":"Frische Bohne"}},
   {"id":"b4","type":"gallery","data":{"asset_ids":["$ASSET1","$ASSET2"]}},
   {"id":"b5","type":"link","data":{"target":"https://example.com/news","label":"Newsletter"}}
 ]}},
 {"name":"areas:sidebar","type":"block","data":{"bricks":[
   {"id":"s1","type":"headline","data":{"text":"Öffnungszeiten"}}
 ]}}
]}
JSON
)
code=$(echo "$PAYLOAD" | curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$DOC_ID/save" \
  -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d @-)
[ "$code" = "200" ] || fail "save = $code"
say "editables saved"

# --- publish ---
code=$(echo "$PAYLOAD" | curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$DOC_ID/publish" \
  -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d @-)
[ "$code" = "200" ] || fail "publish = $code"
say "published (document $DOC_ID)"

# --- verify the public page ---
PUBLIC=$(curl -s "$BASE/demo")
for want in "Tonka-Rösterei" "Handgeröstet seit 1998" "Die Tonka-Rösterei" "Zum Shop" "Sorten des Monats" "Öffnungszeiten"; do
  echo "$PUBLIC" | grep -q "$want" || fail "public page missing: $want"
done
say "public /demo renders the roastery theme"

# --- demo form classes: idempotent (400/409 on duplicates is fine) ---
ensure_class() {
  local key="$1" name="$2" definition="$3"
  curl -s -o /dev/null -w "" -b "$JAR" -X POST "$API/data-classes" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d "{\"key\":\"$key\",\"name\":\"$name\",\"definition\":$definition}" || true
}
CONTACT_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"name","type":"input","required":true},
 {"name":"email","type":"email","required":true},
 {"name":"message","type":"textarea","required":true}
]}
JSON
)
SURVEY_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"name","type":"input","required":true},
 {"name":"email","type":"email","required":true},
 {"name":"rating","type":"number","required":true},
 {"name":"visit","type":"date"},
 {"name":"topic","type":"select","required":true,"options":["qualitaet","service","sortiment"]},
 {"name":"channel","type":"select","options":["web","lokal","telefon"]},
 {"name":"features","type":"multiselect","options":["kaffee","equipment","workshops"]},
 {"name":"visited","type":"checkbox"},
 {"name":"message","type":"textarea"}
]}
JSON
)
ensure_class "demo_contact" "Kontakt-Demo" "$CONTACT_DEFINITION"
ensure_class "demo_survey" "Umfrage-Demo" "$SURVEY_DEFINITION"
say "demo classes ensured"

# --- form demo pages: contact and survey (idempotent) ---
ensure_page() {
  local key="$1" template="$2" title="$3"
  local existing id body
  existing=$(echo "$LIST" | python3 -c '
import json, sys
rows = json.load(sys.stdin)
key = sys.argv[1]
for row in rows:
    if row.get("key") == key and row.get("type") == "page":
        print(row["id"])
        break
' "$key" || true)
  if [ -n "$existing" ]; then
    echo "$existing"
    return
  fi
  body=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
    -d "{\"site_id\":1,\"key\":\"$key\",\"type\":\"page\",\"template\":\"$template\",\"language\":\"de\"}")
  id=$(echo "$body" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
  [ -n "$id" ] || fail "page create $key: $body"
  curl -s -o /dev/null -b "$JAR" -X PUT "$API/documents/$id/settings" \
    -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
    -d "{\"template\":\"$template\",\"seo_title\":\"$title\",\"nav_name\":\"$title\"}" \
    || fail "settings $key"
  code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$id/publish" \
    -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d '{}')
  [ "$code" = "200" ] || fail "publish $key = $code"
  echo "$id"
}
CONTACT_ID=$(ensure_page "kontakt-demo" "site/pages/contact-demo.html" "Kontakt-Demo")
SURVEY_ID=$(ensure_page "umfrage-demo" "site/pages/survey-demo.html" "Umfrage-Demo")
say "form demo pages: /kontakt-demo (Dokument $CONTACT_ID), /umfrage-demo (Dokument $SURVEY_ID)"

# --- survey confirmation email document (published) ---
SURVEY_MAIL_ID=$(echo "$LIST" | python3 -c '
import json, sys
rows = json.load(sys.stdin)
for row in rows:
    if row.get("key") == "survey-confirm" and row.get("type") == "email":
        print(row["id"])
        break
' || true)
if [ -z "$SURVEY_MAIL_ID" ]; then
  BODY=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
    -d '{"site_id":1,"key":"survey-confirm","type":"email","template":"site/emails/survey-confirm.html","language":"de"}')
  SURVEY_MAIL_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
  [ -n "$SURVEY_MAIL_ID" ] || fail "email document create: $BODY"
  code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$SURVEY_MAIL_ID/publish" \
    -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d '{}')
  [ "$code" = "200" ] || fail "publish survey-confirm = $code"
fi
say "survey confirmation email document: $SURVEY_MAIL_ID (TONKAGO_SURVEY_CONFIRM_DOCUMENT_ID)"
echo "Demo-Seite: $BASE/demo (Dokument-ID $DOC_ID)"
echo "Formular-Demos: $BASE/kontakt-demo, $BASE/umfrage-demo (Bestätigungsdokument $SURVEY_MAIL_ID)"
