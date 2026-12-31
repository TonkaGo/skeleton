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
lockfile. At server startup the runtime user copies the files from the
image to the data volume and switches `static/manifest.json` last.
Old hashed files stay available for cached pages. Refresh any generated
HTML after deployment. Prune stale hashes only once old pages have expired.

For a local server, run `sh scripts/build-layout.sh` from the project root
with Bun or Node 22.12+ and npm. This installs public assets into `var/static`.
Build the private themes separately as described below.
Set `TONKAGO_STATIC_DIR` for the script if your data directory differs.
The server reads the `static` subdirectory of its configured data directory.
To build without installing, run `bun run --bun build:layout` in
`frontend` after `bun install --frozen-lockfile`.

## Build email templates

The Docker image build runs Vite and Foundation Inky once. Studio previews
and delivery use the compiled HTML. No CSS request, Node process or Inky
binary is required when sending. The Docker build downloads a checksum-pinned
Inky v2.0.0-beta.11 binary for Linux build hosts on amd64 or arm64.

![Contact email with fictional form data](images/contact-email.png)

### Connect a contact form

1. Create an **Email** document in Studio. Choose the template with path
   `site/emails/contact.inky.html`. Set a subject, a trusted sender and the
   recipient for incoming enquiries.
2. Edit the heading and introduction. Save, preview and publish. Empty headings
   fall back to “New contact request”. Missing visitor fields display a dash.
3. In the project's [form controller](https://tonkago.github.io/TonkaGoDocs/Core/forms/),
   select that email document for delivery. Provide the validated text values
   `name`, `email` and `message` in the email data. Use the visitor's address
   for Reply-To only after validation. The example adds no public form or mail route.
4. Send a test submission to a local mail catcher. Verify line breaks,
   special characters and the narrow layout. Test real mail clients before launch.

Go fills `{{ .Data.message }}` and the other escaped values when rendering.
Form submissions, translations and Studio edits need no rebuild. Keep a
styled wrapper around editable content because the compiler cannot see HTML
that editors insert later.

### Add another template

Copy `templates/site/emails/contact.inky.html` to `receipt.inky.html` in the same folder. Keep exactly one
`<!-- email-styles -->` in the head. The builder reads all `*.inky.html` files directly
inside `templates/site/emails/`. Ordinary HTML templates pass through unchanged. Use letters, numbers, underscores and hyphens for the stem.

- Shared styles live in `frontend/default/email.scss`.
- Add optional styles in `frontend/default/emails/receipt.scss`. Vite discovers
  these automatically. Sass partials starting with an underscore are excluded.
- The builder reads the hashed CSS from the Vite manifest and passes it to
  Inky. It inlines ordinary styles and keeps responsive rules in the email.
  Only Dispatch opts into static Outlook buttons. Keep Go expressions out
  of Outlook conditional comments.

### Build and run

Docker builds the theme tree automatically when you build the project
image. The running application reads `/app/build/themes`. The logical
template name stays `site/emails/contact.inky.html` across builds. Existing
email documents keep their selection.

For local development without Docker run `sh scripts/build-email.sh` from the
project root with [Inky v2.0.0-beta.11](https://github.com/foundation/inky/releases/tag/v2.0.0-beta.11)
on PATH or set `INKY_BIN` to its absolute path. Set
`TONKAGO_THEMES_DIR=./var/build/themes` in the environment of the local
server. Rebuild after **any** template or email SCSS change, then reload
templates or restart the local process. `var/build/themes` is disposable
build output. Keep it outside public files and never edit it directly.

Commit only the readable source and styles. CI builds the runtime tree
before running the Studio preview test against it. No HTML generation
runs for individual messages. TonkaGo fills the saved template with
the current data at render time. To remove a template, reassign its email
documents first, then remove its source and optional SCSS and rebuild.

## Add a second website

For the theme key `shop` create `frontend/shop/main.js` and `frontend/shop/editables.js`. Import each site stylesheet from its own entry. In `frontend/vite.config.ts` use
`input: ["default/main.js", "default/editables.js", "default/email.scss", ...mailStyles, "shop/main.js", "shop/editables.js"]`. Rebuild and deploy both
entries together. The renderer checks the active theme key first and
falls back to `default/main.js`. The helper argument stays `"main"`.
A different bundler must produce the same manifest keys, relative file
paths and CSS arrays.
