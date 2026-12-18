# TonkaGo project skeleton

## Quickstart (fresh server)

```bash
git clone https://github.com/TonkaGo/skeleton.git
cd skeleton
bash scripts/quickstart.sh --dry-run   # preview the steps
bash scripts/quickstart.sh            # clone siblings, write .env, build, start, create admin
```

Requires Docker (with Compose v2). The script clones the sibling
repositories (Core, Shop, Newsletter, AI) next to this checkout,
generates secrets into `.env`, builds Studio + binary in Docker,
starts Postgres + app on port 8080 and creates the first admin
(`ADMIN_USER`/`ADMIN_PASSWORD` env vars override the defaults;
generated passwords are printed once). Updates: pull the repos,
then re-run the script (or `docker compose up -d --build`).


Starting point for a TonkaGo project (Referenz-CMS style): the project owns
its templates, bricks, configuration and data; the CMS core is a Go
dependency (`github.com/tonkago/tonkago`).

**Role of this repository (binding):** the skeleton is a clean, one-time
installation/structure template — it ships no demo data. It contains
only the structure a first installation needs: the theme (layout,
the `default.html` fallback and one example page template,
`editables-test.html`, showing every editable), the thin binary
entry in `cmd/tonkago/` and the installation/update scripts; a new
project starts from it once and evolves separately afterwards,
growing its own controller packages under `controllers/` (see
`controllers/README.md`). After cloning, rename the Go module in
`go.mod` to your project — everything in this repository
(controllers, templates, helpers, config) then belongs to your
project and can be adapted, extended or deleted freely; nothing is
loaded from the upstream skeleton at runtime (the binary is built
from your local copy). Shared reusable functionality belongs in bundles
(TonkaGoShop, TonkaGoNewsletter, TonkaGoAI); they are not compiled in by
default — wire them in `cmd/tonkago/main.go` with
`tonkago.WithBundle(...)` when a project needs them. The core and the
studio never ship project demos. Bricks are also not part of a first
installation: they live in the separate TonkaGoBricks repository and are
mounted via `TONKAGO_BRICKS_DIR` when a project uses them.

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

## Updates (docker pull)

Project images are published to GHCR by CI
(`ghcr.io/tonkago/tonkago`, tags: `latest`, `sha-<commit>`,
semver on `v*` tags). On the server, updates are just a pull +
restart — migrations run automatically on startup:

```bash
# optional: back up first (see docs/deployment.md in the core repo)
docker compose -f docker-compose.yml pull
docker compose -f docker-compose.yml up -d
```

Pin `TONKAGO_IMAGE_TAG=sha-xxxx` in `.env` for reproducible
deploys. Local builds still work via `docker compose up -d --build`
(parent build context, see `scripts/quickstart.sh`).

## Server update script

On the installed server, updates run through `scripts/update.sh`:
it writes a `pg_dump` backup (keeps the newest 10), pulls the new
image, restarts the stack (migrations run automatically) and
prunes dangling images. `bash scripts/update.sh --dry-run`
previews the steps. Pulling from GHCR requires `docker login
ghcr.io` with a token that can read the package
(`read:packages`); the publish workflow checks out the private
sibling repositories with the `GH_PAT` secret (Contents read).

## Lizenz

**Apache License 2.0** – siehe [LICENSE](LICENSE). Der Name "TonkaGo" und die Logos sind Marken, siehe [TRADEMARK.md](TRADEMARK.md).
