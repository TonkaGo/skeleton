# Controllers

This skeleton ships **no controllers** — only the folder convention
your project grows into. Create one package per template area under
`controllers/` and register it in `cmd/tonkago/main.go`:

```
controllers/
  <area>/                  Registrations() []site.Registration (all sites)
  sites/<site-key>/<area>/ Registrations() []site.Registration (one site only)
```

Each area package exposes one entry point:

```go
// Registrations returns this area's controller registrations for the
// project binary.
func Registrations() []site.Registration {
	return []site.Registration{
		{Template: "site/documents/contact.html", Controller: contactPage, Form: contactForm},
	}
}
```

`cmd/tonkago/main.go` only wires the packages together:

```go
tonkago.WithControllers(contact.Registrations()),              // all sites
tonkago.WithSiteControllers("shop", shopArea.Registrations()), // one site
```

Rules:

- Templates are `site/documents/*.html`; a registration needs a page
  controller, a form controller, or both.
- Page and form controllers register independently: a form-only
  registration next to a page-only one for the same key merges.
  Two page (or two form) controllers for the same site + key are a
  startup error.
- Registrations can carry a controller key (`Key`), a fixed view
  and layout (`View`/`Layout`) and fixed parameters (`Params`) —
  pages select a key in their settings, independent of the template.
- Site-scoped registrations win over global ones; other sites fall
  back to the global registration.
- Multisite themes live next to this convention in
  `templates/sites/<site-key>/` (see `docs/deployment.md` in the core).

Project-owned template functions (the equivalent of Twig
extensions) are wired in `main.go` via
`tonkago.WithTemplateFuncs(...)` — put them in a package of your
project (e.g. `helpers/`) if they grow.
