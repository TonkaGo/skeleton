# Your first theme with Node, Vite, SCSS and JavaScript

Start from the Skeleton checkout. Use Node 22.12 or newer in the 22.x
series and npm. The existing `frontend/package.json` already includes
Vite and Sass. Docker uses Bun for the frontend build. The running CMS needs neither Node nor Bun.

## Create the page

Add `templates/site/documents/story.html`. A file in this directory becomes
a page template. The content block fills the main element in
`templates/site/layout.html`.

```html
{{ define "content" }}
  <article class="story" data-story>
    <h1>{{ .Doc.Editable.Input "headline" }}</h1>
    <button type="button" hidden aria-pressed="false" data-contrast>Contrast</button>
    {{ .Doc.Editable.Wysiwyg "body" }}
    {{ .Doc.Editable.Area "sections" }}
  </article>
{{ end }}
```

Keep `{{ .Doc.LayoutStyles "main" }}` inside the layout head and
`{{ .Doc.LayoutScripts "main" }}` before the closing body tag.
They look up the generated files and include styles and scripts from
the bricks on that page. Avoid hard-coding hashed filenames.

## Write the styles and behavior

Create `frontend/default/story.scss`.

```scss
$gold: #f4be36;
.story {
  max-width: 68ch;
  margin-inline: auto;
  padding: clamp(1rem, 4vw, 3rem);
  background: #fff8e5;
  color: #462c19;

  h1 { border-bottom: .2rem solid $gold; }
  button { background: $gold; color: #231606; padding: .6rem 1rem; }
  &.high-contrast { background: white; color: black; }
}
```

Add this to `frontend/default/main.js`. For plain CSS import a `.css` file
instead. Use plain CSS values in that file.

```js
import "./story.scss"

for (const article of document.querySelectorAll("[data-story]")) {
  const button = article.querySelector("[data-contrast]")
  if (!button) continue
  button.hidden = false
  button.addEventListener("click", () => {
    const active = article.classList.toggle("high-contrast")
    button.setAttribute("aria-pressed", String(active))
  })
}
```

## Separate the stylesheets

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

## Add a second website

For the theme key `shop` create `frontend/shop/main.js` and `frontend/shop/editables.js`. Import each site stylesheet from its own entry. In `frontend/vite.config.ts` use
`input: ["default/main.js", "default/editables.js", "default/email.scss", "shop/main.js", "shop/editables.js"]`. Rebuild and deploy both
entries together. The renderer checks the active theme key first and
falls back to `default/main.js`. The helper argument stays `"main"`.
A different bundler must produce the same manifest keys, relative file
paths and CSS arrays.
