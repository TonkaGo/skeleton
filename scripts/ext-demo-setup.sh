#!/usr/bin/env bash
# Writes the extension-demo pieces into the data directory of a
# (running) instance: the custom editable type demo_quote and the
# demo_teaser brick with its own css file. The ext-demo page template
# (templates/site/pages/ext-demo.html) renders both.
#
# Usage:
#   TONKAGO_DATA_DIR=/path/to/data bash scripts/ext-demo-setup.sh
#   (default data dir: ./data relative to this script's repo root)
set -euo pipefail

SKELETON_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
DATA_DIR="${TONKAGO_DATA_DIR:-$SKELETON_ROOT/data}"
BRICKS_DIR="${TONKAGO_BRICKS_DIR:-$DATA_DIR/bricks}"
EDITABLES_DIR="${TONKAGO_EDITABLES_DIR:-$DATA_DIR/editables}"

say() { echo "ok: $1"; }

# --- custom editable type demo_quote ---
mkdir -p "$EDITABLES_DIR/demo_quote"
cat > "$EDITABLES_DIR/demo_quote/brick.json" <<'EOF'
{
  "key": "demo_quote",
  "label": "Zitat (Demo)",
  "editor_kind": "textarea",
  "fields": [
    { "name": "text", "type": "input", "label": "Zitat" }
  ]
}
EOF
cat > "$EDITABLES_DIR/demo_quote/render.html" <<'EOF'
<blockquote class="ext-demo-quote">{{ .text }}</blockquote>
EOF
say "editable demo_quote in $EDITABLES_DIR"

# --- brick demo_teaser with own css ---
mkdir -p "$BRICKS_DIR/demo_teaser"
cat > "$BRICKS_DIR/demo_teaser/brick.json" <<'EOF'
{
  "key": "demo_teaser",
  "label": "Demo-Teaser",
  "css": ["teaser.css"],
  "fields": [
    { "name": "text", "type": "input", "label": "Text" }
  ]
}
EOF
cat > "$BRICKS_DIR/demo_teaser/render.html" <<'EOF'
<div class="ext-demo-teaser">{{ .text }}</div>
EOF
cat > "$BRICKS_DIR/demo_teaser/teaser.css" <<'EOF'
.ext-demo-teaser { border-left: 4px solid #b5651d; padding: 0.5rem 1rem; }
EOF
say "brick demo_teaser in $BRICKS_DIR"
