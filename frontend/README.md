# Vite and SCSS

Use `frontend/default` for the fallback theme. Keep layout markup in
`templates/site` and edit styles in these files.

| Source | Vite manifest key | Used by |
| --- | --- | --- |
| `template.scss` | `default/main.js` | Public pages and Studio previews |
| `editables.scss` | `default/editables.js` | Studio editing iframe only |
| `email.scss` | `default/email.scss` | Shared by Contact and Dispatch |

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
lockfile. When it starts, the server copies the files from the
image to the data volume and switches `static/manifest.json` last.
Old hashed files stay available for cached pages. Refresh any generated
HTML after deployment. Prune stale hashes only once old pages have expired.

For a local server, run `bun install --frozen-lockfile` and
`bun run build:layout` in this folder, or use npm and Node 22.12+. Set
`TONKAGO_FRONTEND_DIST_DIR=./frontend/dist` as in `.env.example` and restart the
server. It copies the build to `static` in its data directory.

## Build emails

Use `bun run --bun build:email` with Inky on PATH or build the Docker image.
See [email sources, SCSS, form values and Docker commands](../docs/frontend.md#build-email-templates).
