# Site-scoped controller areas

Multisite projects keep the controllers of one site in their own
folder tree here, mirroring the global layout one level down:

```
controllers/sites/
  <site-key>/<area>/   Registrations() []site.Registration
```

`<site-key>` is the key of the site in the sites table (the same key
as the matching theme folder `templates/sites/<site-key>/`). Wire
each area in `cmd/tonkago/main.go`:

```go
tonkago.WithSiteControllers("shop", shoparea.Registrations())
```

This skeleton is single-site, so it ships no site folders yet — create
`<site-key>/` when a project grows its first additional site. See
`controllers/README.md` for the registration rules.
