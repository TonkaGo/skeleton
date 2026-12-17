# Controllers

One struct per area, one method per page that needs logic. Pages
without logic need no controller: a document renders its template
directly.

```go
type Contact struct{ site.Controller }

// GET  → key "contact.contact", view site/documents/contact.html
func (Contact) Contact(c *site.Context) error {
	return c.Render(site.Vars{"email": c.Param("email")})
}

// POST of the same page (CSRF and spam checks run in the core first)
func (Contact) ContactSubmit(c *site.FormContext) error {
	if c.Field("email") == "" {
		c.Fail("email", "Please enter an e-mail address.")
		return nil
	}
	c.Flash("Thank you!")
	return nil
}
```

`cmd/tonkago/main.go` wires the controllers:

```go
tonkago.WithActions(controllers.Default{}, controllers.Contact{}),   // all sites
tonkago.WithSiteActions("shop", shopcontrollers.Cart{}),             // one site
```

Rules:

- Key `<controller>.<action>` in kebab-case. Pages pick it in their
  studio settings (field “Controller”).
- View `site/documents/<action>.html`. Use `c.RenderView(...)` or a
  `ViewFor(action string) string` method on the controller for
  another one.
- Values from `c.Render` / `c.Set` arrive in the template as
  `.Controller.<key>`.
- `c.Document` holds title, path, language and `Property("key")`.
  `c.Redirect`, `c.RedirectPermanent`, `c.NotFound`, `c.Status`,
  `c.Header` and `c.Layout` steer the response.
- Site-scoped actions (`WithSiteActions`) win over global ones for
  their site. Put them under `controllers/sites/<site-key>/`.
- A malformed controller stops the start, so `go test ./...` catches
  it early (see `controllers_test.go`).

Full reference: `docs/controllers.md` in the core repository
(actions, layouts per page, area rules, bricks).

Project-owned template functions are wired in `main.go` via
`tonkago.WithTemplateFuncs(...)` (package `helpers/`).
