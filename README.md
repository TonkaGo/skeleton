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
(TonkaGoShop, TonkaGoNewsletter, TonkaGoAI), not here. All three are
registered in `cmd/tonkago/main.go` and load in the studio. The core and the studio never
ship project demos.

```
cmd/tonkago/      thin binary entry (bootstraps tonkago.Run)
templates/site/   the site theme (project-owned, core never overwrites it)
templates/areas/  legacy brick mount (TONKAGO_BRICKS_DIR now points at
                  the core's bricks/ submodule; bundle bricks ship in
                  the binaries and can be overridden by same-key folders)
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

Working on the core at the same time? Uncomment the `replace` line in
`go.mod` and point it at your local core checkout — every core edit
takes effect immediately. Publishing a change: tag a new core version,
then `go get github.com/tonkago/tonkago@latest` here.
