# TonkaGo project skeleton

Starting point for a TonkaGo project (ReferenceCMS style): the project owns
its templates, bricks, configuration and data; the CMS core is a Go
dependency (`github.com/tonkago/tonkago`).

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

Private module auth (once per machine): `gh auth setup-git` and a
`~/.netrc` entry (machine github.com, login <github-user>, password
<gh-token>), plus `GOPRIVATE=github.com/tonkago/*,github.com/TonkaGo/*`.

Working on the core at the same time? Uncomment the `replace` line in
`go.mod` and point it at your local core checkout — every core edit
takes effect immediately. Publishing a change: tag a new core version,
then `go get github.com/tonkago/tonkago@latest` here.
