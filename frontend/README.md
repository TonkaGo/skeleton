# Frontend-Layouts (Vite)

Jede Site kann ihr eigenes Frontend-Layout haben. Ein Layout ist ein
Ordner unter `frontend/` mit dem Build-Einstieg `main.js` (zieht SASS und
JS nach), z. B.:

```
frontend/
  vite.config.ts
  demo-layout/
    main.js            ← Entry: importiert Sass + Site-Script
    sass/site.scss     ← Styles (SCSS)
    icons/logo.svg     ← statische Icons (per CSS url() eingebunden)
```

Der Ordnername muss dem **Site-Key** entsprechen; der Fallback ist
`default` (die Standard-Site). Vite erzeugt Content-Hashes und eine
`manifest.json`; der Core liest sie und stellt die Dateien unter
`/static/` bereit.

## Bauen und installieren

```bash
bash scripts/build-layout.sh                       # lokal: var/static
TONKAGO_STATIC_DIR=/pfad/zum/static bash scripts/build-layout.sh
```

Beim Einsatz im Docker-Volume (`/data/static`):

```bash
TONKAGO_STATIC_DIR=$PWD/var/static bash scripts/build-layout.sh
docker cp var/static/. tonkago-tonkago-1:/data/static/
```

## Einbinden im Layout-Template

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

Ohne Build (leerer Manifest) bleibt die Ausgabe leer, die Seite läuft
weiter — Styles können also schrittweise umgestellt werden.

## Neues Layout

Ordner neben `demo-layout/` anlegen (Name = Site-Key), in
`vite.config.ts` unter `rollupOptions.input` ergänzen und bauen.
