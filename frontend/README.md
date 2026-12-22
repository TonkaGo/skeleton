# Vite and SCSS

Use `frontend/default` for the fallback theme. Keep layout markup in
`templates/site` and edit styles in these three files.

| Source | Vite manifest key | Used by |
| --- | --- | --- |
| `template.scss` | `default/main.js` | Public pages and Studio previews |
| `editables.scss` | `default/editables.js` | Studio editing iframe only |
| `email.scss` | `default/email.scss` | Dispatch at build time |

The JavaScript entries import their matching SCSS files. Keep the following
calls in the layout head. The second call skips the brick styles already
included by the first one.

```html
{{ .Doc.LayoutStyles "main" }}
{{ if .Doc.Editmode }}
  {{ .Doc.LayoutStyles "editables" "no-brick-css" }}
{{ end }}
```

Place `{{ .Doc.LayoutScripts "main" }}` just before the closing body tag.
Static files can be requested directly. Never store credentials in them.

## Build the website

Run `docker compose up -d --build --no-deps tonkago` after changes on an
installed project. Docker builds the frontend with Bun and the checked-in
lockfile. At server startup the runtime user copies the files from the
image to the data volume and switches `static/manifest.json` last.
Old hashed files stay available for cached pages. Refresh any generated
HTML after deployment. Prune stale hashes only once old pages have expired.

For a local server, run `sh scripts/build-layout.sh` from the project root
with Bun or Node 22.12+ and npm. The script installs into `var/static`.
Set `TONKAGO_STATIC_DIR` for the script if your data directory differs.
The server reads the `static` subdirectory of its configured data directory.
To build without installing, run `bun run --bun build:layout` in
`frontend` after `bun install --frozen-lockfile`.

## Build Dispatch

Edit `inky/dispatch.html` and `frontend/default/email.scss`. Keep the
`<!-- email-styles -->` marker in the head. Run `sh inky/build.sh` with
Foundation Inky v2.0.0-beta.11 on PATH or set `INKY_BIN` to its absolute path.
The script builds Vite entries, reads the CSS filename from
`frontend/dist/.vite/manifest.json` and passes the HTML with CSS to Inky.
Commit the compiled `templates/site/emails/dispatch.inky.html` with the
sources. Rebuild the image to deploy. Email clients receive inline styles
and media queries without loading your Vite assets. Docker and the running
CMS use the compiled template without invoking Inky.
