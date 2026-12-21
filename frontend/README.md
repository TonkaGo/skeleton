# Frontend layouts (Vite)

Every site can have its own frontend layout. A layout is a folder under
`frontend/` with the build entry `main.js` (which pulls in the SASS and JS), for
example:

```
frontend/
  vite.config.ts
  demo-layout/
    main.js            ← entry: imports SASS and the site script
    sass/site.scss     ← styles (SCSS)
    icons/logo.svg     ← static icons (included with CSS url())
```

The folder name must match the **site key**; the fallback is `default` (the
standard site). Vite creates content hashes and a `manifest.json`. The core reads
the manifest and serves the files under `/static/`.

`demo-layout/` is only an example. For the standard site, rename it to `default/`
and change the entry in `vite.config.ts` to `default/main.js`; otherwise the core
does not find it.

## Build and install

```bash
bash scripts/build-layout.sh                       # local: var/static
TONKAGO_STATIC_DIR=/path/to/static bash scripts/build-layout.sh
```

When the files live in the Docker volume (`/data/static`):

```bash
bash scripts/build-layout.sh
docker compose cp var/static/. tonkago:/data/static/
```

## Include in the layout template

```html
<head>
  …
  {{ .Doc.LayoutStyles "main" }}
</head>
<body>
  …
  {{ .Doc.LayoutScripts "main" }}
</body>
```

Without a build (empty manifest), the output contains no files of the layout and
the page keeps working, so you can move styles over step by step.

## New layout

Create a folder next to `demo-layout/` (name = site key), add its `main.js` to
`rollupOptions.input` in `vite.config.ts` and build.
