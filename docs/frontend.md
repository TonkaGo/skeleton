# Your first theme with Node, Vite, SCSS and JavaScript

Start from the Skeleton checkout. Use Node 22.12 or newer in the 22.x
series and npm. The existing `frontend/package.json` already includes
Vite and Sass. Node is only needed while building assets.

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

## Build and deploy

Run these commands from the project root.

```sh
cd frontend
npm install
npm run build:layout
cd ..
```

Commit the generated package lock and use `npm ci` on subsequent clean builds.
`frontend/dist/.vite/manifest.json` must contain `default/main.js` with a
JavaScript file and CSS array. The server also accepts `manifest.json` in
the root of its static directory and checks that path first.

For a local process, `bash scripts/build-layout.sh` builds and installs
into `var/static` by default. It replaces the generated assets and manifest
directories. Keep unrelated files elsewhere.

For Skeleton Compose, templates are part of the image and static files
live in a volume. Rebuild the image for the new page, then copy the compiled
assets before installing the new manifest. This example assumes the default
`/data/static` and a running development installation.

```sh
docker compose up -d --build --no-deps tonkago
docker compose cp frontend/dist/assets tonkago:/data/static/
docker compose cp frontend/dist/.vite/manifest.json tonkago:/data/static/manifest.json
```

In Studio choose `story.html` on a page, enter a headline and body, add
a brick and publish. Refresh cached HTML after deploying new hashes.
Check that the CSS and JS requests under `/static/` return 200 and that
the Contrast button toggles. If the button stays hidden, verify the manifest
key, layout scripts and browser console. Keep previous hashed files while
old pages are still cached.

## Add a second website

For the theme key `shop` create `frontend/shop/main.js` and import its own
stylesheet. In `frontend/vite.config.ts` use
`input: ["default/main.js", "shop/main.js"]`. Rebuild and deploy both
entries together. The renderer checks the active theme key first and
falls back to `default/main.js`. The helper argument stays `"main"`.
A different bundler must produce the same manifest keys, relative file
paths and CSS arrays.
