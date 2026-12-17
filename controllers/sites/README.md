# Site-scoped controllers

Multisite projects keep the controllers of one site here:

```
controllers/sites/
  <site-key>/   one Go package with that site's controller structs
```

`<site-key>` is the key of the site in the sites table (the same key
as the theme folder `templates/sites/<site-key>/`). Wire them in
`cmd/tonkago/main.go`:

```go
tonkago.WithSiteActions("shop", shop.Cart{}, shop.Checkout{})
```

For their site, they win over global actions with the same key. Create
`<site-key>/` once a project grows its first additional site. See
`controllers/README.md` for the conventions.
