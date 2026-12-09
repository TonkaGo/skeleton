# TonkaGo project skeleton

Starting point for a TonkaGo project (Referenz-CMS style): the project owns
its templates, bricks, configuration and data; the CMS core is a Go
dependency (`github.com/tonkago/tonkago`).

**Role of this repository (binding):** the skeleton is a one-time
installation/structure template. A new project starts from it once — its
templates, controllers and `scripts/demo-setup.sh` (which creates the demo
and form pages, shop products and confirmation documents in a running
instance) are part of that initial load. Live projects evolve separately
afterwards; shared reusable functionality belongs in bundles
(TonkaGoShop, TonkaGoNewsletter), not here. The core and the studio never
ship project demos.

```
cmd/tonkago/      thin binary entry (bootstraps tonkago.Run)
templates/site/   the site theme (project-owned, core never overwrites it)
templates/areas/  bricks (submodule TonkaGoBricks, customer can change)
config/           project config + config/local overrides
public/           built assets (studio dist, site builds)
var/              mutable data: storage/, cache/, editables/
```

## Local development

```bash
cp .env.example .env          # set TONKAGO_SESSION_SECRET (>= 64 chars)
go run ./cmd/tonkago migrate
TONKAGO_USER_PASSWORD=... go run ./cmd/tonkago user create admin admin@example.tld Admin --admin
go run ./cmd/tonkago serve
```

For an editable showcase, run `scripts/demo-editables-setup.sh` with
`TONKAGO_BASE`, `TONKAGO_USER` and `TONKAGO_PASSWORD` set. It creates a new
`editables-demo` document and does not replace an existing one. The template
shows the core editables, including input, textarea, WYSIWYG, link, image,
PDF, video, snippet, select, checkbox, multiselect, numeric, date, table,
relations, renderlet, scheduled bricks and a repeated `.Doc.Block`. Numeric
bounds, precision and required are checked by Studio, not enforced by the
server. Date is a calendar date with limited output formats. A matching
Core/Studio build is required. The script creates a generated PNG, an
`editables_demo` thumbnail preset and a reusable snippet; setup is not
transactional, so an error may leave these resources behind. PDF and video
start empty; select a local asset in the Studio. The Renderlet is a
registered read-only project callback and cannot choose arbitrary URLs or
controller actions.

For a separate focused Video/Snippet/Renderlet/ScheduledBlock page, run
`bash scripts/demo-embedded-editables-setup.sh`. The additional page and
snippet are created only if their keys are unused.

`templates/site/pages/pdf-editable-demo.html` is an additional standalone
PDF example. Only actual PDF assets are accepted. Document conversion and
ReferenceCMS PDF thumbnail/upload options are not implemented.

Working on the core at the same time? Uncomment the `replace` line in
`go.mod` and point it at your local core checkout — every core edit
takes effect immediately. Publishing a change: tag a new core version,
then `go get github.com/tonkago/tonkago@latest` here.
