# Helpers

Your own functions for templates. Write a Go function and give it a name in
`helpers.go`:

```go
func Funcs() template.FuncMap {
	return template.FuncMap{"shout": Shout}
}

func Shout(text string) string { return strings.ToUpper(text) + "!" }
```

Use it in a template, or call it in a controller as `helpers.Shout(text)`:

```html
{{ .Document.Title | shout }}
```

A name that a bundle uses already replaces the function of the bundle.
[More about helpers](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/template-helpers.md)
