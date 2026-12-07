# TonkaGo project skeleton

Starting point for a TonkaGo project (Referenz-CMS style): the project owns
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

Working on the core at the same time? Uncomment the `replace` line in
`go.mod` and point it at your local core checkout — every core edit
takes effect immediately. Publishing a change: tag a new core version,
then `go get github.com/tonkago/tonkago@latest` here.

## Page controller example

The project binary registers a read-only controller for
`site/pages/controller-demo.html`. Select this template on a page to see
published objects of the optional `demo_article` class. The controller
uses `PageRequest.Objects`, passes the result as `.Controller.Articles`
and runs for both public delivery and Studio preview. If the class does
not exist or has no published objects, the page displays an empty-state
message. Database errors are returned instead of being hidden.

The separate `site/pages/contact-demo.html` template demonstrates a protected
POST controller. Create a `demo_contact` object class with `name`, `email`
and `message` fields before using it. Submissions create unpublished objects
attributed to the system; they do not send email. Studio preview cannot
submit the form. Controller changes require rebuilding the project binary.
Other form controllers can call `FormRequest.Email.Send` with a published
email document, explicit recipients, and `EmailMessage.Data` for the template.
Validate inputs and recipients in project code. A send with an unknown outcome
may already have succeeded; retrying it can produce a duplicate. Sending email
and creating an object are not one transaction.

The `site/pages/newsletter-demo.html` example requests explicit consent and
uses the same email document type for double opt-in. Create and publish an
email document on the same site using `site/emails/newsletter-confirm.html`,
set its ID as `TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID` in the project
environment, and configure the site's main domain and SMTP. The confirmation
link is inserted as `.Data.ConfirmationURL`; preview does not submit forms.
Use Mailpit and synthetic addresses for local tests. The newsletter queue and
personalized snapshot builder are prepared but are not yet connected to the
Studio or automatic bulk delivery. The optional newsletter example link uses
`.Data.UnsubscribeURL`.
