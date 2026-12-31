# TonkaGo Skeleton

The starting point for a new project with
[TonkaGo](https://github.com/TonkaGo/TonkaGoCore). You copy the skeleton once,
then the code is yours: templates, controllers, configuration. The CMS itself
stays a dependency that you update.

[Create a page with Node, Vite, SCSS and JavaScript](docs/frontend.md)

## Contact email

Edit the [Contact source](templates/site/emails/contact.inky.html) and
[SCSS](frontend/default/emails/contact.scss). Docker compiles Contact
and Dispatch into a private runtime directory. Git holds only the sources.
In Studio,
choose the contact template on an email document and edit its heading
and introduction. [Connect your form and add another template](docs/frontend.md#build-email-templates).

![Contact email preview with sample form data](docs/images/contact-email.png)

## Install

You need Docker with Compose v2, Git and OpenSSL.

```bash
git clone https://github.com/TonkaGo/skeleton.git
cd skeleton
bash scripts/quickstart.sh --dry-run   # only shows the steps
bash scripts/quickstart.sh
```

The script generates private secrets in `.env`, builds this checkout and
starts the project on loopback. Save the generated password immediately.
Use `ADMIN_USER`, `ADMIN_EMAIL` and `TONKAGO_PORT` for the initial installation.
Open http://localhost:8080/admin and create a document using the default
template. Use `docker compose up -d` for later starts. Use distinct project
directories and ports for separate sites. Configure HTTPS and secure cookies
before public use. The project builds on the images `ghcr.io/tonkago/core` and
`ghcr.io/tonkago/studio`. Editors need bricks to fill a page: [choose yours](bricks/README.md).

## What is where

| Path | Content |
|---|---|
| `cmd/tonkago/main.go` | entry point: controllers, template functions, cron jobs |
| `controllers/` | page logic, see [controllers/README.md](controllers/README.md) |
| `helpers/` | your own template functions, see [README](helpers/README.md) |
| `cmd/tonkago/bundles.go` | the installed bundles, written by `tonkago require` |
| `bricks/` | content blocks for editors, see [README](bricks/README.md) |
| `templates/site/` | layout and page templates, see [README](templates/site/README.md) |
| `frontend/` | Separate SCSS for templates, editables and emails with Vite, see [README](frontend/README.md) |
| `config/` | your own configuration files, for example workflows (`TONKAGO_WORKFLOWS_FILE`) |
| `scripts/` | `quickstart.sh` installs the project, `update.sh` makes a backup and puts your changes online. Both use `database.sh` |

A new project starts with one layout and one default page. No sample
controllers, customer data, cron jobs or bundles are registered. Keep
the existing project files when upgrading an installed site.

## Adapt

**Change the module name.** At first, the project is called
`github.com/TonkaGo/skeleton`:

```bash
go mod edit -module github.com/mycompany/website
sed -i 's#github.com/TonkaGo/skeleton/#github.com/mycompany/website/#' cmd/tonkago/main.go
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

**Bricks** are the content blocks for editors. They belong to your project, in
[`bricks/`](bricks/README.md). Add ready-made ones or write your own.

**Bundles** are optional. The [command line tool](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/project-tool.md)
adds and removes them:

```bash
tonkago require shop newsletter
bash scripts/update.sh
```

## Upgrade

One command of the
[command line tool](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/project-tool.md)
finds the newest version, asks you, makes a backup and updates the site:

```bash
tonkago update           # everything
tonkago update studio    # only the Studio
tonkago update forms     # only one bundle
```

| Option | Effect |
|---|---|
| `--check` | shows the new versions and changes nothing |
| `--prepare` | changes and builds the project without touching the running site |
| `--yes` | does not ask |

You need Docker and Git on the server. The tool
[installs without Go](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/project-tool.md) too. Core, Studio and each bundle
have their own version in `go.mod`, where 2026.12.0 is written
[as `v1.202612.0`](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/versions.md#versions-in-gomod). If a part needs a newer Core, the command
raises it too and shows that before it asks. It then sets the images in the
`Dockerfile`, builds the project, checks that all versions fit together and
commits the three files. Your templates and bricks stay as they are. If
something fails before the update starts, the old versions come back and the site
keeps running.

Read the [changelog](https://github.com/TonkaGo/TonkaGoCore/blob/main/CHANGELOG.md)
first. In a project with your own Go code use `--prepare`, run
`GOWORK=off go test ./...` and deploy after that.

## Deploy your own changes

After you changed templates or code, `bash scripts/update.sh` puts the current
checkout online. `tonkago update` uses the same script. It

1. builds the image while the site is running,
2. shows the [maintenance page](#maintenance-page) and stops the application,
3. saves the database and `/data` in `backups/`,
4. runs migrations, adds missing translations, starts and checks the site.

`--dry-run` only shows the plan. The script needs a single Compose host with
Bash, flock, Docker Compose, tar and sha256sum. Keep a separate copy of `.env`
and delete old backups yourself. The dashboard shows administrators how large they
are. Run `bash scripts/update.sh --measure-backups` after you deleted some. The application itself
cannot read the backups.

If a migration fails, the site stays offline. Look at the logs, check
`sha256sum -c SHA256SUMS` in the backup folder, then restore the database, the
files and the previous version together. The files `checkout` and `image` in the
backup name that version.

## Maintenance page

`templates/site/maintenance.html` is the page that visitors see while an
administrator has locked the website (**System settings**, **Maintenance
mode**) and while `scripts/update.sh` has stopped the application. During an
update a small container named `<project>-maintenance` answers on the same
port with status 503. When an update fails, the page stays until you remove
the container with the command that the script prints. The switch, the texts
and the template are described in the
[Core documentation](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/maintenance.md).

## Database roles

Run `bash scripts/quickstart.sh` for a fresh installation and
`bash scripts/update.sh` for an existing one. Keep the generated `.env`
private and back it up separately. The server uses `tg_runtime` and
automatic migrations are disabled. The maintenance CLI uses the PostgreSQL
owner connection for migrations only. Starting Compose alone on a fresh
database skips role creation and migrations.

The update script saves a database dump and files before migration.
A database dump does not include cluster login roles. When restoring to a
new cluster, recreate the matching roles and restore the matching private
configuration. Keep the pre-upgrade image available for rollback.

A bundle with its own tables gets a schema such as `tg_newsletter` and a login
that reaches only this schema. `scripts/database.sh` creates both, runs the
migrations and writes the address to `.env`. If you set the address yourself,
the script leaves this bundle alone. See the [Core guide](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/bundles.md#separate-sql-accounts).

## Optional SMTP profiles

To enable profile selection, copy
`config/mailer.example.yaml` to `config/mailer.yaml`. Adapt the site
keys, provide both DSNs through the private server environment and rebuild.
Grant profile access in Roles before sending. The example is inactive.
See [mail configuration](https://tonkago.github.io/TonkaGoDocs/Core/emails/#named-transports).

### Limits and monitoring

Compose restarts both containers after a reboot and limits the application to
4 GB of memory and 512 processes. Set `TONKAGO_MEMORY_LIMIT`, `TONKAGO_CPU_LIMIT`
(`0` = no limit) or `TONKAGO_PIDS_LIMIT` in `.env` to change it. Let an external
monitor call `/readyz`: `/healthz` stays 200 when the database is missing.

### Container permissions

The CMS runs as UID 10001 without Linux capabilities. The image filesystem is
read-only and the process cannot gain privileges when executing programs.
Keep uploads and persistent application data in the project volume at `/data`.
Temporary files in `/tmp` disappear on restart. Store application code in Git
and rebuild the image to deploy changes. Keep the Docker socket and other
projects' directories out of the container.
