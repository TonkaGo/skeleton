# TonkaGo Skeleton

Startpunkt für ein neues Projekt mit
[TonkaGo](https://github.com/TonkaGo/TonkaGoCore). Du kopierst das Skeleton
einmal, danach gehört der Code dir: Templates, Controller, Konfiguration. Das CMS
selbst bleibt eine Abhängigkeit, die du aktualisierst.

## Installieren

Voraussetzung: Docker mit Compose v2, Git und OpenSSL.

```bash
git clone https://github.com/TonkaGo/skeleton.git
cd skeleton
bash scripts/quickstart.sh --dry-run   # zeigt nur die Schritte
bash scripts/quickstart.sh
```

Das Skript holt den Core in den Nachbarordner `../tonkago`, schreibt `.env` mit
zufälligen Schlüsseln, baut das Image, startet alles und legt den Admin an. Das
Passwort erscheint **einmal** in der Ausgabe.

Studio: <http://localhost:8080/admin>

| Variable | Standard | Bedeutung |
|---|---|---|
| `ADMIN_USER` | `admin` | Name des ersten Benutzers |
| `ADMIN_PASSWORD` | zufällig | eigenes Passwort vorgeben |

Danach geht es weiter mit
[Erste Schritte](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/getting-started.md).

## Was wo liegt

| Pfad | Inhalt |
|---|---|
| `cmd/tonkago/main.go` | Einstieg: Controller, Template-Funktionen, Cron-Jobs, Bundles |
| `controllers/` | Logik der Seiten, siehe [controllers/README.md](controllers/README.md) |
| `helpers/` | eigene Template-Funktionen |
| `templates/site/` | Layout und Seitenvorlagen, siehe [README](templates/site/README.md) |
| `frontend/` | CSS und JavaScript mit Vite, siehe [README](frontend/README.md) |
| `config/` | Konfiguration, zum Beispiel Workflows |
| `scripts/` | Installation, Update, Frontend-Build |

Beispiele zum Abschauen: `editables-test.html` zeigt jedes bearbeitbare Feld,
`contact.html` mit `controllers/contact.go` ein Formular.

## Anpassen

**Modulnamen ändern.** Das Projekt heisst anfangs `github.com/TonkaGo/skeleton`:

```bash
go mod edit -module github.com/meinefirma/website
grep -rl 'github.com/TonkaGo/skeleton' --include='*.go' . \
  | xargs sed -i 's#github.com/TonkaGo/skeleton#github.com/meinefirma/website#g'
```

**Seite mit Logik**, in `controllers/default.go` als Vorbild:

```go
type News struct{ site.Controller }

func (News) List(c *site.Context) error {
	return c.Render(site.Vars{"title": "News"})
}
```

In `main.go` bei `tonkago.WithActions(…)` ergänzen: `controllers.News{}`. Die Seite
verwendet das Template `templates/site/documents/list.html`, benannt nach der
Methode, und zeigt den Wert mit `{{ .Controller.title }}`.

**Bricks:** Das Image enthält die
[Standard-Bricks](https://github.com/TonkaGo/TonkaGoBricks). Für eigene einen
Ordner `bricks/` anlegen und im `Dockerfile` statt `tonkago/bricks` kopieren.

**Bundles** wie KI, Newsletter, SEO oder Shop sind nicht eingebaut. Repo in den
Nachbarordner klonen, dann:

```go
import newsletter "github.com/TonkaGo/TonkaGoNewsletter"

tonkago.WithBundle(newsletter.Bundle()),
```

In `go.mod` das Modul mit einer `replace`-Zeile auf den Nachbarordner zeigen
lassen und den Ordner im `Dockerfile` mitkopieren.

## Entwickeln

Templates live bearbeiten, ohne das Image neu zu bauen:

```yaml
# docker-compose.override.yml
services:
  tonkago:
    volumes:
      - ./templates:/app/templates
```

| Änderung | Danach |
|---|---|
| Templates | `docker compose restart tonkago` |
| Go-Code | `docker compose up -d --build` |
| CSS, JavaScript | `bash scripts/build-layout.sh`, dann `docker compose cp var/static/. tonkago:/data/static/` |
| `.env` | `docker compose up -d` |

Ganz ohne Docker, mit eigener PostgreSQL-Datenbank:

```bash
cp .env.example .env              # Datenbank und TONKAGO_SESSION_SECRET eintragen
set -a; source .env; set +a
export TONKAGO_USER_PASSWORD='…'  # mindestens 12 Zeichen, mit Sonderzeichen
go run ./cmd/tonkago migrate
go run ./cmd/tonkago user create admin admin@example.com Admin --admin
go run ./cmd/tonkago serve
```

Tests: `go test ./...`

## Aktualisieren

**Mit eigenem Code** (der Normalfall): neuen Stand des Cores holen und das Image
neu bauen. Vorher die Datenbank sichern.

```bash
(umask 077; docker compose exec -T postgres pg_dump -U tonkago -d tonkago | gzip > backup.sql.gz)
git -C ../tonkago pull --recurse-submodules
docker compose up -d --build
```

Datenbank-Migrationen laufen beim Start von selbst.

**Mit fertigem Image:** `scripts/update.sh` sichert die Datenbank, holt
`ghcr.io/tonkago/tonkago`, startet neu und räumt alte Images auf.

> Das fertige Image enthält das unveränderte Skeleton. Hast du eigene Templates
> oder Go-Code, würde es deinen Stand ersetzen. Veröffentliche dann ein eigenes
> Image und trage es in `docker-compose.yml` ein.

Feste Version: `TONKAGO_IMAGE_TAG=sha-…` in `.env`.

## Produktiv betreiben

- HTTPS über einen Reverse Proxy, dann `TONKAGO_COOKIE_SECURE=true`. Der Server
  lauscht absichtlich nur auf `127.0.0.1`.
- SMTP-Zugang setzen, sonst verschickt das CMS keine E-Mails.
- Datenbank **und** das Volume `tonkago-data` sichern.

Alle Einstellungen:
[Betriebshandbuch](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/deployment.md).

## Lizenz

**Apache License 2.0** – siehe [LICENSE](LICENSE). Der Name "TonkaGo" und die Logos sind Marken, siehe [TRADEMARK.md](TRADEMARK.md).
