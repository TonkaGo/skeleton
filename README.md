# TonkaGo Skeleton

The starting point for a new project with
[TonkaGo](https://github.com/TonkaGo/TonkaGoCore). You copy the skeleton once,
then the code is yours: templates, controllers, configuration. The CMS itself
stays a dependency that you update.

## Install

You need Docker with Compose v2, Git and OpenSSL.

```bash
git clone https://github.com/TonkaGo/skeleton.git
cd skeleton
bash scripts/quickstart.sh --dry-run   # only shows the steps
bash scripts/quickstart.sh
```

The script fetches the core into the sibling folder `../tonkago`, writes `.env`
with random keys, builds the image, starts everything and creates the admin. The
password appears **once** in the output.

Studio: <http://localhost:8080/admin>

| Variable | Default | Meaning |
|---|---|---|
| `ADMIN_USER` | `admin` | name of the first user |
| `ADMIN_PASSWORD` | random | set your own password |

If the script reports `user create failed`, create the admin yourself. The
password needs at least 12 characters, including a special character:

```bash
export TONKAGO_USER_PASSWORD='…'
docker compose exec -e TONKAGO_USER_PASSWORD tonkago \
  /app/tonkago user create admin admin@example.com Admin --admin
```

Continue with
[Getting started](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/getting-started.md).

## What is where

| Path | Content |
|---|---|
| `cmd/tonkago/main.go` | entry point: controllers, template functions, cron jobs, bundles |
| `controllers/` | page logic, see [controllers/README.md](controllers/README.md) |
| `helpers/` | optional directory for your own template functions |
| `templates/site/` | layout and page templates, see [README](templates/site/README.md) |
| `frontend/` | CSS and JavaScript with Vite, see [README](frontend/README.md) |
| `config/` | your own configuration files, for example workflows (`TONKAGO_WORKFLOWS_FILE`) |
| `scripts/` | installation, update, frontend build |

A new project starts with one layout and one default page. No sample
controllers, customer data, cron jobs or bundles are registered. Keep
the existing project files when upgrading an installed site.

## Adapt

**Change the module name.** At first, the project is called
`github.com/TonkaGo/skeleton`:

```bash
go mod edit -module github.com/mycompany/website
```

**A page with logic** can start in a new `controllers/news.go` file.

```go
type News struct{ site.Controller }

func (News) List(c *site.Context) error {
	return c.Render(site.Vars{"title": "News"})
}
```

Add `controllers.News{}` to `tonkago.WithActions(…)` in `main.go`. The page uses
the template `templates/site/documents/list.html`, named after the method, and
shows the value with `{{ .Controller.title }}`.

**Bricks:** The image contains the
[standard bricks](https://github.com/TonkaGo/TonkaGoBricks). For your own, create
a folder `bricks/` and copy it in the `Dockerfile` instead of `tonkago/bricks`.

**Bundles** such as AI, Newsletter, SEO or Shop are not built in. Clone the
repository into the sibling folder, then:

```go
import newsletter "github.com/TonkaGo/TonkaGoNewsletter"

tonkago.WithBundle(newsletter.Bundle()),
```

In `go.mod`, point the module to the sibling folder with a `replace` line, and
copy the folder in the `Dockerfile` as well.

## Develop

Edit templates live, without rebuilding the image:

```yaml
# docker-compose.override.yml
services:
  tonkago:
    volumes:
      - ./templates:/app/templates
```

| Change | Afterwards |
|---|---|
| Templates | `docker compose restart tonkago` |
| Go code | `docker compose up -d --build` |
| CSS, JavaScript | `bash scripts/build-layout.sh`, then `docker compose cp var/static/. tonkago:/data/static/` |
| `.env` | `docker compose up -d` |

Without Docker, with your own PostgreSQL database:

```bash
cp .env.example .env              # set the database and TONKAGO_SESSION_SECRET
set -a; source .env; set +a
export TONKAGO_USER_PASSWORD='…'  # at least 12 characters, with a special character
go run ./cmd/tonkago migrate
go run ./cmd/tonkago user create admin admin@example.com Admin --admin
go run ./cmd/tonkago serve
```

Tests: `go test ./...`

## Update

**With your own code** (the normal case): fetch the new state of the core and
rebuild the image. Back up the database first.

```bash
(umask 077; docker compose exec -T postgres pg_dump -U tonkago -d tonkago | gzip > backup.sql.gz)
git -C ../tonkago pull --recurse-submodules
docker compose up -d --build
```

Database migrations run on their own at startup.

**With the ready-made image:** `scripts/update.sh` backs up the database, fetches
`ghcr.io/tonkago/tonkago`, restarts and cleans up old images.

> The ready-made image contains the unchanged skeleton. If you have your own
> templates or Go code, it would replace your state. In that case, publish your
> own image and enter it in `docker-compose.yml`.

Fixed version: `TONKAGO_IMAGE_TAG=sha-…` in `.env`.

## Run in production

- HTTPS through a reverse proxy, then `TONKAGO_COOKIE_SECURE=true`. By design, the
  server only listens on `127.0.0.1`.
- Set the SMTP access, otherwise the CMS does not send e-mails.
- Back up the database **and** the volume `tonkago-data`.

All settings:
[operations guide](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/deployment.md).

## License

**Apache License 2.0**, see [LICENSE](LICENSE). The name "TonkaGo" and the logos are trademarks, see [TRADEMARK.md](TRADEMARK.md).

## Bundle translations

Run `tonkago translations install` after installing or updating bundles. This adds missing entries and keeps saved edits. In Studio, open **Translations**, select `studio`, then choose **Bundle · <name>**. Edit a cell, save and reload the affected view. The explicit `--overwrite` option resets existing catalog entries across bundles and Core. The quickstart and update scripts run this command automatically.

## Server diagnostics

The application container rotates its JSON logs at 10 MB per file and
keeps up to three files. Restrict Docker access to trusted operators.
Use constant messages with the Core `slog` handler and keep credentials,
form content and AI prompts out of messages, progress updates and job names.
Server startup failures print the error type. CLI commands retain their
interactive diagnostics.
