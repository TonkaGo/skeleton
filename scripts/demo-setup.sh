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
    if row.get("key") == "demo" and row.get("type") == "document":
        print(row["id"])
' || true)
for id in $DELETE_IDS; do
  curl -s -b "$JAR" -X DELETE "$API/documents/$id?force=true" -H "X-CSRF-Token: $CSRF" > /dev/null || true
done

# --- create the page with the skeleton demo template ---
BODY=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
  -d '{"site_id":1,"key":"demo","type":"document","template":"site/documents/demo.html","language":"de"}')
DOC_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
[ -n "${DOC_ID:-}" ] || fail "document create: $BODY"

# --- settings (template rides along like the studio form does) ---
code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X PUT "$API/documents/$DOC_ID/settings" \
  -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
  -d '{"template":"site/documents/demo.html","seo_title":"Tonka-Rösterei Demo","nav_name":"Demo"}')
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
  local key="$1" name="$2" definition="$3" group="${4:-}"
  local group_json=""
  [ -n "$group" ] && group_json=",\"group_name\":\"$group\""
  curl -s -o /dev/null -w "" -b "$JAR" -X POST "$API/classes" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d "{\"key\":\"$key\",\"name\":\"$name\"$group_json,\"definition\":$definition}" || true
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
    if row.get("key") == key and row.get("type") == "document":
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
CONTACT_ID=$(ensure_page "kontakt-demo" "site/documents/contact-demo.html" "Kontakt-Demo")
FORM_DEMO_ID=$(ensure_page "form-demo" "site/documents/demo-form.html" "Formular-Demo")
say "backend-editable form demo: /form-demo (Dokument $FORM_DEMO_ID)"
SURVEY_ID=$(ensure_page "umfrage-demo" "site/documents/survey-demo.html" "Umfrage-Demo")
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

# --- shop demo: classes, products, pages, order confirmation email ---
SHOP_TEMPLATE_ROOT="$SKELETON_ROOT/../TonkaGoShop/templates/site"
if [ -d "$SHOP_TEMPLATE_ROOT" ]; then
  mkdir -p "$SKELETON_ROOT/templates/site/pages" "$SKELETON_ROOT/templates/site/emails"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-catalog.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-product.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-checkout.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-cart.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-confirm.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/pages/shop-rental.html" "$SKELETON_ROOT/templates/site/documents/"
  cp -f "$SHOP_TEMPLATE_ROOT/emails/shop-order-confirm.html" "$SKELETON_ROOT/templates/site/emails/"
  say "shop templates copied from TonkaGoShop"
fi
SHOP_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"title","type":"input","required":true},
 {"name":"description","type":"textarea"},
 {"name":"prices","type":"number","required":true},
 {"name":"stock","type":"number","required":true},
 {"name":"images","type":"assets"},
 {"name":"active","type":"checkbox"},
 {"name":"product_type","type":"select","options":["kauf","vermietung"],"required":true},
 {"name":"categories","type":"multiselect"},
 {"name":"countries","type":"countries"},
 {"name":"visible_target","type":"select","options":["all","customer","group"]},
 {"name":"customer_email","type":"email"},
 {"name":"group","type":"input"}
]}
JSON
)
CATEGORY_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"title","type":"input","required":true},
 {"name":"description","type":"textarea"}
]}
JSON
)
VARIANT_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"sku","type":"input","required":true},
 {"name":"title","type":"input","required":true},
 {"name":"prices","type":"number"},
 {"name":"stock","type":"number"},
 {"name":"ean","type":"input"},
 {"name":"active","type":"checkbox"}
]}
JSON
)
DISCOUNT_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"kind","type":"select","options":["quantity","period","code"],"required":true},
 {"name":"percent","type":"number","required":true},
 {"name":"min_quantity","type":"number"},
 {"name":"valid_from","type":"date"},
 {"name":"valid_to","type":"date"},
 {"name":"code","type":"input"},
 {"name":"target","type":"select","options":["all","customer","group"]},
 {"name":"customer_email","type":"email"},
 {"name":"group","type":"input"},
 {"name":"active","type":"checkbox","required":true}
]}
JSON
)
PAYMENT_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"provider","type":"select","options_provider":"shop_providers","required":true},
 {"name":"label","type":"input"},
 {"name":"note","type":"textarea"},
 {"name":"target","type":"select","options":["all","customer","group"]},
 {"name":"customer_email","type":"email"},
 {"name":"group","type":"input"},
 {"name":"countries","type":"countries"},
 {"name":"active","type":"checkbox","required":true}
]}
JSON
)
ORDER_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"product","type":"input","required":true},
 {"name":"quantity","type":"number","required":true},
 {"name":"price","type":"number"},
 {"name":"unit_price","type":"number"},
 {"name":"discounts","type":"input"},
 {"name":"code","type":"input"},
 {"name":"currency","type":"input"},
 {"name":"cart_items","type":"fieldcollection","options":["position"]},
 {"name":"status","type":"select","options":["open","requested","confirmed","paid","shipped","cancelled","refunded"]},
 {"name":"name","type":"input","required":true},
 {"name":"email","type":"email","required":true},
 {"name":"address","type":"textarea","required":true},
 {"name":"address_street","type":"input"},
 {"name":"address_house_number","type":"input"},
 {"name":"address_postal_box","type":"input"},
 {"name":"address_zip","type":"input"},
 {"name":"address_city","type":"input"},
 {"name":"address_country","type":"country"},
 {"name":"billing_street","type":"input"},
 {"name":"billing_house_number","type":"input"},
 {"name":"billing_postal_box","type":"input"},
 {"name":"billing_zip","type":"input"},
 {"name":"billing_city","type":"input"},
 {"name":"billing_country","type":"country"},
 {"name":"billing_address","type":"textarea"},
 {"name":"shipping_method","type":"input"},
 {"name":"shipping_price","type":"number"},
 {"name":"payment","type":"input"},
 {"name":"payment_note","type":"input"},
 {"name":"tracking_code","type":"input"},
 {"name":"tracking_url","type":"input"},
 {"name":"country","type":"country"}
]}
JSON
RESERVATION_DEFINITION=$(cat <<JSONEOF
{"fields":[
 {"name":"product","type":"input","required":true},
 {"name":"title","type":"input"},
 {"name":"from_date","type":"date","required":true},
 {"name":"to_date","type":"date","required":true},
 {"name":"days","type":"number"},
 {"name":"price","type":"number"},
 {"name":"currency","type":"input"},
 {"name":"status","type":"select","options":["requested","confirmed","paid","shipped","cancelled","expired"]},
 {"name":"name","type":"input"},
 {"name":"email","type":"email"},
 {"name":"address","type":"textarea"}
]}
JSONEOF
)
RESERVATION_CONTACT_DEFINITION=$(cat <<JSONEOF
{"fields":[
 {"name":"reservation","type":"input","required":true},
 {"name":"product","type":"input"},
 {"name":"name","type":"input","required":true},
 {"name":"email","type":"email","required":true},
 {"name":"address","type":"textarea","required":true}
]}
JSONEOF
)
)
# --- shop cart position field collection (deep-validated by the core) ---
curl -s -o /dev/null -b "$JAR" -X POST "$API/fieldcollections" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -d '{"key":"position","title":"Shop-Position","fields":{"fields":[{"name":"product","type":"input","required":true},{"name":"title","type":"input"},{"name":"quantity","type":"number","required":true},{"name":"unit_price","type":"number","required":true},{"name":"price","type":"number","required":true},{"name":"discounts","type":"input"}]}}' || true
SHIPPING_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"title","type":"input","localized":true,"required":true},
 {"name":"price","type":"number"},
 {"name":"currency","type":"input"},
 {"name":"pickup","type":"checkbox"},
 {"name":"weight_grid","type":"textarea"},
 {"name":"countries","type":"countries"},
 {"name":"country_prices","type":"textarea"},
 {"name":"active","type":"checkbox"}
]}
JSON
)
CUSTOMER_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"name","type":"input","required":true},
 {"name":"email","type":"email","required":true},
 {"name":"address","type":"textarea","required":true},
 {"name":"address_street","type":"input"},
 {"name":"address_house_number","type":"input"},
 {"name":"address_postal_box","type":"input"},
 {"name":"address_zip","type":"input"},
 {"name":"address_city","type":"input"},
 {"name":"address_country","type":"country"},
 {"name":"billing_street","type":"input"},
 {"name":"billing_house_number","type":"input"},
 {"name":"billing_postal_box","type":"input"},
 {"name":"billing_zip","type":"input"},
 {"name":"billing_city","type":"input"},
 {"name":"billing_country","type":"country"},
 {"name":"billing_address","type":"textarea"},
 {"name":"group","type":"input"}
]}
JSON
)
CURRENCY_DEFINITION=$(cat <<'JSON'
{"fields":[
 {"name":"from","type":"input","required":true},
 {"name":"to","type":"input","required":true},
 {"name":"rate","type":"number","required":true}
]}
JSON
)
ensure_class "shop_product" "ShopProdukt" "$SHOP_DEFINITION" "Shop"
ensure_class "shop_category" "ShopCategory" "$CATEGORY_DEFINITION" "Shop"
ensure_class "shop_variant" "ShopVariant" "$VARIANT_DEFINITION" "Shop"
ensure_class "shop_discount" "ShopDiscount" "$DISCOUNT_DEFINITION" "Shop"
ensure_class "shop_order" "ShopBestellung" "$ORDER_DEFINITION" "Shop"
ensure_class "shop_shipping" "ShopVersand" "$SHIPPING_DEFINITION" "Shop"
ensure_class "shop_customer" "ShopKunde" "$CUSTOMER_DEFINITION" "Shop"
# Central payment provider list (Select Options): referenced by
# shop_payment.provider via options_provider (idempotent create;
# duplicates are fine on re-runs).
curl -s -o /dev/null -b "$JAR" -X POST "$API/select-options" -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -d '{"key":"shop_providers","title":"Zahlungsarten (Provider)","options":[{"value":"invoice","label":"Rechnung"},{"value":"prepay","label":"Vorauskasse"},{"value":"installment","label":"Ratenzahlung"}]}' || true
ensure_class "shop_payment" "ShopZahlungsart" "$PAYMENT_DEFINITION" "Shop"
ensure_class "shop_currency" "ShopWechselkurs" "$CURRENCY_DEFINITION" "Shop"
ensure_class "shop_reservation" "ShopReservierung" "$RESERVATION_DEFINITION" "Shop"
ensure_class "shop_reservation_contact" "ShopReservierungKontakt" "$RESERVATION_CONTACT_DEFINITION" "Shop"
say "shop classes ensured (product, category, variant, discount, order)"

# --- shop pages (catalog, product, checkout) ---
SHOP_ID=$(ensure_page "shop" "site/documents/shop-catalog.html" "Shop")
SHOP_PRODUCT_ID=$(ensure_page "shop/produkt" "site/documents/shop-product.html" "Produkt")
SHOP_CHECKOUT_ID=$(ensure_page "shop/bestellung" "site/documents/shop-checkout.html" "Bestellung")
SHOP_CART_ID=$(ensure_page "shop/warenkorb" "site/documents/shop-cart.html" "Warenkorb")
SHOP_CONFIRM_ID=$(ensure_page "shop/bestaetigung" "site/documents/shop-confirm.html" "Bestätigung")
SHOP_RENTAL_ID=$(ensure_page "shop/vermietung" "site/documents/shop-rental.html" "Vermietung")
say "shop pages: /shop (Dokument $SHOP_ID), /shop/produkt ($SHOP_PRODUCT_ID), /shop/bestellung ($SHOP_CHECKOUT_ID)"

# --- two demo products under /shop (idempotent by key) ---
PRODUCT_KEY="bohne-250g"
PRODUCT_PATH="/shop/$PRODUCT_KEY"
PRODUCT_BODY=$(curl -s -b "$JAR" "$API/objects?path=$PRODUCT_PATH" || true)
if ! echo "$PRODUCT_BODY" | grep -q "\"path\":\"$PRODUCT_PATH\""; then
  curl -s -o /dev/null -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d '{"kind":"object","key":"bohne-250g","class":"shop_product","data":{"title":"Tonka-Bohne 250g","description":"Rund, süßlich, mit Vanille-Ton.","prices":{"CHF":2450},"stock":25,"active":true,"product_type":"kauf","categories":"bohnen"}}' \
    || fail "product create bohne-250g"
  curl -s -o /dev/null -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d '{"kind":"object","key":"espresso-1kg","class":"shop_product","data":{"title":"Espresso-Mischung 1kg","description":"Kleine Chargen, große Aromen.","prices":{"CHF":6200,"EUR":5900},"stock":10,"active":true,"product_type":"kauf","categories":"bohnen"}}' \
    || fail "product create espresso-1kg"
  say "shop products created (publish them in the studio or via API)"
  # Category folder + one category object (idempotent by path/key).
  CATEGORY_FOLDER=$(curl -s -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d '{"kind":"folder","key":"shop-kategorien"}' | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
  curl -s -o /dev/null -b "$JAR" -X POST "$API/objects" -H "X-CSRF-Token: $CSRF" \
    -H "Content-Type: application/json" \
    -d '{"kind":"object","key":"bohnen","class":"shop_category","data":{"title":"Kaffeebohnen","description":"Ganze Bohnen und Mahlkaffee."}}' \
    || fail "category create bohnen"
  say "shop category bohnen created"
else
  say "shop products already present"
fi

# --- order confirmation email document ---
ORDER_MAIL_ID=$(echo "$LIST" | python3 -c '
import json, sys
rows = json.load(sys.stdin)
for row in rows:
    if row.get("key") == "shop-order-confirm" and row.get("type") == "email":
        print(row["id"])
        break
' || true)
if [ -z "$ORDER_MAIL_ID" ]; then
  BODY=$(curl -s -b "$JAR" -X POST "$API/documents" -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" \
    -d '{"site_id":1,"key":"shop-order-confirm","type":"email","template":"site/emails/shop-order-confirm.html","language":"de"}')
  ORDER_MAIL_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
  [ -n "$ORDER_MAIL_ID" ] || fail "shop email document create: $BODY"
  code=$(curl -s -o /dev/null -w "%{http_code}" -b "$JAR" -X POST "$API/documents/$ORDER_MAIL_ID/publish" \
    -H "X-CSRF-Token: $CSRF" -H "Content-Type: application/json" -d '{}')
  [ "$code" = "200" ] || fail "publish shop-order-confirm = $code"
fi
say "shop order email document: $ORDER_MAIL_ID (TONKAGO_SHOP_ORDER_DOCUMENT_ID)"

echo "Demo-Seite: $BASE/demo (Dokument-ID $DOC_ID)"
echo "Formular-Demos: $BASE/form-demo, $BASE/kontakt-demo, $BASE/umfrage-demo (Bestätigungsdokument $SURVEY_MAIL_ID)"
echo "Shop: $BASE/shop, Bestellung mit TONKAGO_SHOP_ORDER_DOCUMENT_ID=$ORDER_MAIL_ID"
