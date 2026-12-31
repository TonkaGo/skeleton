
## 2026.12.4

Uses Core 2026.12.4 and Studio 2026.12.1. A new project starts with fewer files.

- `scripts/` holds only three files: `quickstart.sh`, `update.sh` and `database.sh`.
- `tonkago update` replaces `scripts/upgrade.sh`, with the same options.
- The server installs the frontend when it starts. `entrypoint.sh` and `install-layout.sh` are gone.
- Build the frontend with `bun run build:layout` or `bun run build:email` in `frontend/`.
- `scripts/update.sh --measure-backups` replaces `backup-size.sh`.
- `docs/` is gone. The guide is [online](https://docs.tonkago.com/Core/frontend/) with all others.
- The rules for contributions are in the Core repository.
- The image starts even when the checkout has private file permissions (`umask 077`). Before, the server could not read its own files.
- Guides, tests and examples no longer reach the server.

Existing projects can stay as they are. To follow, raise Core first. Then take over the `Dockerfile` and `scripts/` together.

## 2026.12.3

Uses Core 2026.12.3 and Studio 2026.12.1. Administrators see available updates and the size of the backups on the dashboard.

- `scripts/update.sh` tells the dashboard how large the backups are (`scripts/backup-size.sh`). The application gets only the size, never the backups.

## 2026.12.2

Uses Core 2026.12.2 and Studio 2026.12.0.

- Your own template functions have a place: `helpers/`. See [helpers](helpers/README.md).
- Fewer files in the root folder: `inky/build.sh` is now `scripts/build-email.sh`, `public/` is gone, and the rules for contributions are in `.github/`.

## 2026.12.1

Uses Core 2026.12.1 and Studio 2026.12.0.

- `tonkago require shop` and `tonkago remove shop` add and remove bundles. They write `cmd/tonkago/bundles.go`; `main.go` passes it on. See the [command line tool](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/project-tool.md).
- Bundles with their own tables work without further setup. Each gets its own schema and database login.
- `scripts/upgrade.sh` also raises bundles of other authors.

## 2026.12.0

First stable version. TonkaGo leaves the beta. Uses Core and Studio 2026.12.0. A brick with an error no longer takes the page down.

- The project builds on the packages `ghcr.io/tonkago/core` and `ghcr.io/tonkago/studio`. The Studio is no longer built on your server.
- Bricks are no longer downloaded during the build. They belong to the project, in `bricks/`.
- `scripts/upgrade.sh studio` or `scripts/upgrade.sh forms` updates one part. Before the site is touched, the command checks that all versions fit together. It works without `scripts/version.sh`.
- Removed: `quickstart.sh --image` and the image `ghcr.io/tonkago/tonkago`.

An existing project keeps working. To change it over, take the last part of the `Dockerfile` and copy the bricks you use to `bricks/` first, otherwise their content disappears from the pages.

## v1.0.0-rc.14

Uses Core v1.0.0-rc.14 and Studio v1.0.0-rc.4.

- `scripts/upgrade.sh` raises Core, bundles, Studio, Bricks and Go to matching versions, then updates the site. It needs no Go on the server.
- `scripts/quickstart.sh --image` installs the finished image `ghcr.io/tonkago/tonkago`. Each version tag publishes it for amd64 and arm64.

To use the command in an existing project, copy `scripts/upgrade.sh` and `scripts/version.sh`.

## v1.0.0-rc.9

Uses Core v1.0.0-rc.9 with the matching Studio. Postgres starts again after a reboot. The application is limited to 4 GB of memory and 512 processes, adjustable in `.env`. Update with `scripts/update.sh`.

## v1.0.0-rc.7

Uses Core v1.0.0-rc.7. Visitors only get the thumbnails of images on a page, no longer the original. Templates that contain `/asset/…` for an image must use `.Doc.Asset.URL`. Update with `scripts/update.sh`.

## v1.0.0-rc.6

Uses Core v1.0.0-rc.6 with the matching Studio. Update with `scripts/update.sh`.

## v1.0.0-rc.4

Uses Core v1.0.0-rc.4 with the matching Studio. Update with `scripts/update.sh`.

## v1.0.0-rc.1

Release candidate for 1.0 with Core, Studio and Bricks v1.0.0-rc.1. Update with `scripts/update.sh`.

## v0.2.0-beta.1

Uses the published TonkaGoCore Go module without local path replacements.
Update Core and installed bundles together and test with `GOWORK=off`.

## v0.2.0-beta.2

Versioned Core migrations and a maintenance script with exclusive locking, private data backup and readiness checks.

## v0.2.0-beta.3

- Uses TonkaGoCore v0.2.0-beta.5 with the matching Studio and Bricks versions.
- Vite builds separate entries for the layout, editables and Dispatch emails. The image installs the built files on start.
- CI actions use fixed versions.

## v0.2.0-beta.4

Uses TonkaGoCore v0.2.0-beta.6 with the matching Studio version. Server messages follow the profile language, folder tiles and lists share one toolbar.

## v0.2.0-beta.5

Uses TonkaGoCore v0.2.0-beta.7 with the matching Studio version. The global asset grid offers tiles, failed theme changes restore all files.

## v0.2.0-beta.6

Uses TonkaGoCore v0.2.0-beta.8 with the matching Studio version: error log, colour styles with company colours in `config/studio.yaml` and fixed saved tabs. Run the migrations.

## v0.2.0-beta.7

Uses TonkaGoCore v0.2.0-beta.10 with the matching Studio version. Users can add a profile picture and sign in with named passkeys. Run the migrations when you update.

## v0.2.0-beta.8

The button and unsubscribe link of the example email line up with the text.

## v0.2.0-beta.9

Uses TonkaGoCore v0.2.0-beta.11 with the matching Studio version. Administrators choose the default colour style in the system settings or with `TONKAGO_STUDIO_STYLE`.

## v0.2.0-beta.10

Uses TonkaGoCore v0.2.0-beta.12 with the matching Studio version: filters that each user can save, and editing several objects or assets together. Run the migrations, Core adds one table.

## v0.2.0-beta.11

Uses TonkaGoCore v0.2.0-beta.13 with the matching Studio version: rules for class fields and the completeness of objects per language. No migration.

## v0.2.0-beta.12

Uses TonkaGoCore v0.2.0-beta.14 with the matching Studio version: licences with an end date and duplicate files for assets. Run the migrations, Core adds one table.

## v0.2.0-beta.13

Uses TonkaGoCore v0.2.0-beta.15. The bundle [TonkaGoPIM](https://github.com/TonkaGo/TonkaGoPIM) for imports needs this version.

## v0.2.0-beta.14

Uses TonkaGoCore v0.2.0-beta.16 with the matching Studio version: time-limited links for pages and files. Run the migrations, Core adds one table.

## v0.2.0-beta.15

Uses Core v0.2.0-beta.17 with the matching Studio: a time-limited link ends on a day chosen in the calendar.

## v0.2.0-beta.16

Uses Core v0.2.0-beta.18.

## v0.2.0-beta.17

Uses Core v0.2.0-beta.19.

## v0.2.0-beta.18

Uses Core v0.2.0-beta.20.

## v0.2.0-beta.19

Uses Core v0.2.0-beta.21.

## v0.2.0-beta.20

Uses Core v0.2.0-beta.22.

## v0.2.0-beta.21

The quickstart sets `TONKAGO_PUBLIC_SCHEME=http`, so language links and links in mails work without HTTPS. Set it to `https` behind TLS.

## v0.2.0-beta.22

Uses the current Studio version.

## v0.2.0-beta.23

Uses the Studio version that reads typed dates with the day first.

## v0.2.0-beta.24

Uses Core v0.2.0-beta.24 and the Studio with translated editor labels.

## v0.2.0-beta.25

Uses Core v0.2.0-beta.26 and the Studio with the updated browser router.

## v0.2.0-beta.33

Uses Core v0.2.0-beta.31. Document folders have a filter, and open lists follow changes. Column edges follow the pointer.

## v0.2.0-beta.32

Uses Core v0.2.0-beta.30 with the maintenance mode. `scripts/update.sh` shows the page `templates/site/maintenance.html` while the application is stopped.

## v0.2.0-beta.31

The log console of the cron jobs follows light and dark mode.

## v0.2.0-beta.30

Every section of an editor or bundle has its own link, and its name appears on hover. Bundle pages use the slim tab bar. System health shows the bundle versions over the full width and links to the cron jobs.

## v0.2.0-beta.29

The document editor and its preview have square corners.

## v0.2.0-beta.28

The document editor uses the slim Studio scrollbar.

## v0.2.0-beta.27

Uses Core v0.2.0-beta.29 with clear messages for unknown languages and websites.

## v0.2.0-beta.26

Uses Core v0.2.0-beta.28 with own form field types, complete forms in bricks, fields side by side and a CAPTCHA that administrators can set in Studio.
