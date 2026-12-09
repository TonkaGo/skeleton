#!/usr/bin/env bash
# End-to-End-Nachweis der Erweiterungspunkte (ARCHITECTURE.md
# §Erweiterbarkeit): baut das Skeleton-Binary, startet es gegen eine
# Wegwerf-PostgreSQL mit dem ext-demo Datenset und prüft ohne
# Core-Änderungen: Plugin-Bereich mit Rechten, eigener Feldtyp,
# Publish-Veto (Before-Hook), Worker-/Public-Route, Custom-Editable und
# Brick mit eigenem CSS.
#
# Usage: bash scripts/ext-demo-e2e.sh
set -euo pipefail

PG=ext-demo-e2e-pg
PG_PORT=5435
export PATH="$HOME/.local/go/bin:$HOME/go/bin:$PATH"

SKELETON_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$SKELETON_ROOT"

fail() { echo "FAIL: $1" >&2; docker rm -f "$PG" >/dev/null 2>&1 || true; kill "$SERVER_PID" >/dev/null 2>&1 || true; exit 1; }
say() { echo "ok: $1"; }

cleanup() { docker rm -f "$PG" >/dev/null 2>&1 || true; kill "$SERVER_PID" >/dev/null 2>&1 || true; }
trap cleanup EXIT

docker rm -f "$PG" >/dev/null 2>&1 || true
docker run -d --name "$PG" -e POSTGRES_USER=tonkago -e POSTGRES_PASSWORD=tonkago -e POSTGRES_DB=tonkago \
  -p "$PG_PORT:5432" postgres:16-bookworm >/dev/null
for _ in $(seq 1 60); do
  docker exec "$PG" pg_isready -U tonkago -d tonkago >/dev/null 2>&1 && break
  sleep 1
done
docker exec "$PG" pg_isready -U tonkago -d tonkago >/dev/null || fail "postgres not ready"

DATA_DIR=$(mktemp -d)
export TONKAGO_DATA_DIR="$DATA_DIR"
export TONKAGO_DATABASE_URL="postgres://tonkago:tonkago@localhost:$PG_PORT/tonkago?sslmode=disable"
export TONKAGO_SESSION_SECRET="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
export TONKAGO_COOKIE_SECURE="false"
export TONKAGO_THEMES_DIR="$SKELETON_ROOT/templates"
unset TONKAGO_SMTP_HOST 2>/dev/null || true
BASE="http://127.0.0.1:8091"
API="$BASE/admin/api/v1"

# Extension datenset before startup: custom editable + brick with css.
bash scripts/ext-demo-setup.sh

go build -o "$DATA_DIR/tonkago-skeleton" ./cmd/tonkago || fail "build"

export TONKAGO_BIND_ADDR="127.0.0.1:8091"
export TONKAGO_USER_PASSWORD="s3cret-password"
"$DATA_DIR/tonkago-skeleton" migrate >/dev/null || fail "migrate"
"$DATA_DIR/tonkago-skeleton" user create admin admin@example.com Admin --admin >/dev/null || fail "user create"
"$DATA_DIR/tonkago-skeleton" serve >"$DATA_DIR/server.log" 2>&1 &
SERVER_PID=$!
for _ in $(seq 1 60); do
  code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/healthz" || true)
  [ "$code" = "200" ] && break
  sleep 1
done
[ "$code" = "200" ] || { cat "$DATA_DIR/server.log" >&2; fail "healthz"; }
say "server up"

# --- public route of the bundle ---
body=$(curl -s "$BASE/b/demo/ping")
echo "$body" | grep -q '"bundle":"demo"' || fail "public route: $body"
say "public route /b/demo/ping"

# --- plugin route without session redirects ---
code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/admin/plugins/demo/index")
[ "$code" = "307" ] || fail "anonymous plugin = $code, want 307"
say "plugin area redirects without session"

# --- login ---
JAR=$(mktemp)
code=$(curl -s -o /dev/null -w "%{http_code}" -c "$JAR" -X POST "$API/auth/login" \
  -H "Content-Type: application/json" -d '{"username":"admin","password":"s3cret-password"}')
[ "$code" = "200" ] || fail "login = $code"
CSRF=$(curl -s -b "$JAR" "$API/auth/me" | grep -o '"csrf_token":"[^"]*"' | cut -d'"' -f4)
[ -n "$CSRF" ] || fail "no csrf token"
say "login"

# --- admin area with nav group + permission ---
PLUGINS=$(curl -s -b "$JAR" "$API/plugins")
echo "$PLUGINS" | grep -q '"key":"demo"' || fail "plugin list: $PLUGINS"
echo "$PLUGINS" | grep -q '"parent":"extensions"' || fail "nav parent: $PLUGINS"
echo "$PLUGINS" | grep -q 'demo.manage' || fail "permissions: $PLUGINS"
PAGE=$(curl -s -b "$JAR" -w "\n%{http_code}" "$BASE/admin/plugins/demo/index")
code=$(echo "$PAGE" | tail -1)
[ "$code" = "200" ] || { echo "$PAGE" >&2; fail "plugin page = $code"; }
PAGE=$(curl -s -b "$JAR" "$BASE/admin/plugins/demo/index")
echo "$PAGE" | grep -q "Demo-Bundle" || fail "plugin page content"
# POST without CSRF token → 403 (guard), not 405.
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$BASE/admin/plugins/demo/index")
[ "$code" = "403" ] || fail "plugin POST without CSRF = $code, want 403"
say "admin area + nav group + permission + CSRF"

# --- native studio module (D4): manifest pointer + module file ---
echo "$PLUGINS" | grep -q '"studio_module":"/studio-module.js"' || fail "studio_module missing: $PLUGINS"
MODULE=$(curl -s -b "$JAR" "$BASE/admin/plugins/demo/studio-module.js")
echo "$MODULE" | grep -q 'registerTab' || fail "studio module content: $MODULE"
say "native studio module served"

# --- field type descriptor ---
TYPES=$(curl -s -b "$JAR" "$API/fieldtypes")
echo "$TYPES" | grep -q '"name":"demo_color"' || fail "field type missing: $TYPES"
echo "$TYPES" | grep -q '"editor_kind":"select"' || fail "editor_kind: $TYPES"
echo "$TYPES" | grep -q '"group":"Demo"' || fail "group: $TYPES"
say "custom field type demo_color registered (descriptor)"

# --- class with the custom field type; validation server-side ---
DEF='{"fields":[{"name":"color","type":"demo_color","options":["rot","gold"],"required":true},{"name":"approved","type":"checkbox"}]}'
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/classes" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d "{\"name\":\"DemoGuarded\",\"definition\":$DEF}")
[ "$code" = "201" ] || fail "class create = $code"
say "class with demo_color field created"

# --- invalid option value rejected server-side ---
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"kind":"object","key":"ungueltig","class":"DemoGuarded","data":{"color":"gruen"}}')
[ "$code" = "400" ] || fail "invalid demo_color value = $code, want 400"
say "demo_color validates server-side"

# --- publish veto (Before hook) without approved ---
BODY=$(curl -s -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"kind":"object","key":"geschuetzt","class":"DemoGuarded","data":{"color":"rot"}}')
OBJ_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
[ -n "${OBJ_ID:-}" ] || fail "object create: $BODY"
VETO=$(curl -s -b "$JAR" -X POST "$API/objects/$OBJ_ID/publish" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d '{"base_version":1}')
echo "$VETO" | grep -q 'nicht genehmigt' || fail "veto missing: $VETO"
say "BeforePublish veto blocks unapproved object"

# --- approved object publishes ---
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/objects/$OBJ_ID" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"data":{"color":"gold","approved":true},"base_version":1}')
[ "$code" = "200" ] || fail "update = $code"
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/objects/$OBJ_ID/publish" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d '{"base_version":2}')
[ "$code" = "200" ] || fail "approved publish = $code"
say "approved object publishes"

# --- demo page with custom editable + css brick ---
BODY=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
  -d '{"site_id":1,"key":"ext-demo","type":"page","template":"site/pages/ext-demo.html","language":"de"}')
DOC_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
[ -n "${DOC_ID:-}" ] || fail "document create: $BODY"
PAYLOAD='{"editables":['
PAYLOAD+='{"name":"quote","type":"demo_quote","data":{"text":"Kurze Ladezeiten, lange Freude."}},'
PAYLOAD+='{"name":"areas:main","type":"block","data":{"bricks":[{"id":"t1","type":"demo_teaser","data":{"text":"Demo-Teaser"}}]}}'
PAYLOAD+=']}'
code=$(echo "$PAYLOAD" | curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$DOC_ID/save" \
  -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d @-)
[ "$code" = "200" ] || fail "save editables = $code"
PUBLISH=$(echo "$PAYLOAD" | curl -s -b "$JAR" -X POST "$API/documents/$DOC_ID/publish" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d @-)
echo "$PUBLISH" | grep -q '"error"' && fail "publish page: $PUBLISH"
# The default site (no domain) renders its root document: set it.
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/sites/1" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d "{\"root_document_id\":$DOC_ID}")
[ "$code" = "200" ] || fail "site root = $code"
say "page published"
RENDER=$(curl -s "$BASE/ext-demo")
echo "$RENDER" | grep -q 'ext-demo-quote' || { echo "render: $RENDER" >&2; fail "custom editable render missing"; }
# Editmode preview carries the studio marker with the declared widget kind.
PREVIEW=$(curl -s -b "$JAR" "$API/documents/$DOC_ID/preview")
echo "$PREVIEW" | grep -q 'data-tonkago-editable="quote"' || fail "preview marker missing"
echo "$PREVIEW" | grep -q 'data-tonkago-editor-kind="textarea"' || fail "editor kind marker missing"
say "editor kind marker in preview"
echo "$RENDER" | grep -q 'ext-demo-teaser' || fail "brick render missing"
echo "$RENDER" | grep -q '/brick-assets/demo_teaser/teaser.css' || { echo "render: $RENDER" >&2; fail "brick css url missing"; }
say "custom editable + css brick rendered"
code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/brick-assets/demo_teaser/teaser.css")
[ "$code" = "200" ] || fail "brick asset = $code"
curl -s "$BASE/brick-assets/demo_teaser/teaser.css" | grep -q 'ext-demo-teaser' || fail "brick css content"
say "brick asset served"

# --- system settings (ReferenceCMS-style): catalog, retention precedence ---
SETTINGS=$(curl -s -b "$JAR" "$API/settings")
echo "$SETTINGS" | grep -q '"key":"versions.keep_steps_documents"' || fail "settings catalog missing: $SETTINGS"
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/settings/versions.keep_steps_documents" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"value":15}')
[ "$code" = "204" ] || fail "setting update = $code"
SETTING=$(curl -s -b "$JAR" "$API/settings")
echo "$SETTING" | grep -q '"value":15' || fail "setting value missing"
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/settings/versions.keep_steps_documents" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"value":0}')
[ "$code" = "400" ] || fail "invalid number = $code, want 400"
# Language fallback rules: unknown code rejected, valid chain accepted.
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/languages/de" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"name":"Deutsch","is_default":true,"active":true,"fallbacks":["zz"]}')
[ "$code" = "400" ] || fail "unknown fallback = $code, want 400"
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/languages/de" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" -d '{"name":"Deutsch","is_default":true,"active":true,"fallbacks":[],"is_mandatory":true}')
[ "$code" = "200" ] || fail "mandatory de = $code"
say "system settings, retention and language rules verified"

echo "EXT-DEMO-E2E_OK"
