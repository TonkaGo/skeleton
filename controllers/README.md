# Controllers

Page and form controllers live **one folder per template area** — the
page logic and its form logic stay together in one package:

```
controllers/
  defaults/    fixed-view actions (default.home, default.video, …)
  contact/     form example (page + form in one package)
  sites/ca/    site-scoped example (wired for site key "ca")
  <area>/                  Registrations() []site.Registration (all sites)
  controllerstest/         shared test fakes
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
tonkago.WithControllers(defaults.Registrations()),     // all sites
tonkago.WithControllers(contact.Registrations()),      // all sites
tonkago.WithSiteControllers("ca", ca.Registrations()), // site "ca" only
```

Rules:

- Templates are `site/documents/*.html`; a registration needs a page
  controller, a form controller, or both.
- Page and form controllers register independently: a form-only
  registration next to a page-only one for the same template merges.
  Two page (or two form) controllers for the same site + template are
  a startup error.
- Site-scoped registrations win over global ones for the same
  template; other sites fall back to the global registration.
- Multisite themes live next to this convention in
  `templates/sites/<site-key>/` (see `docs/deployment.md` in the core).

Project-owned template functions (the equivalent of Twig
extensions) live in the top-level `helpers/` package and are wired
in `main.go` via `tonkago.WithTemplateFuncs(helpers.Funcs())`
(service-backed closures are merged there).
