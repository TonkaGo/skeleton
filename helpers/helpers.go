// Package helpers bundles project-owned template functions — the
// equivalent of Twig extensions in the reference stack. Wire them in
// the project binary with tonkago.WithTemplateFuncs(helpers.Funcs());
// service-backed functions (scheduler status, lookups) are merged in
// main.go, so this package stays free of core internals.
package helpers

import (
	"html/template"
	"os"
	"strings"
	"time"
	"unicode"
)

// Funcs returns the project template functions.
func Funcs() template.FuncMap {
	return template.FuncMap{
		"slugify":  Slugify,
		"truncate": Truncate,
		"year":     func() int { return time.Now().Year() },
		"mailto":   Mailto,
	}
}

// Slugify lowercases s and replaces runs of non-alphanumerics with
// single hyphens (a small URL-key helper for templates).
func Slugify(s string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// Truncate cuts s to at most n runes and appends an ellipsis when cut.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

// Mailto renders a mailto link for address with the address as text.
func Mailto(address string) template.HTML {
	escaped := template.HTMLEscapeString(address)
	return template.HTML(`<a href="mailto:` + escaped + `">` + escaped + `</a>`)
}

// EmailCSS returns a template function that yields the contents of
// the CSS file at path (read once), for embedding into email
// templates via <style>{{ email_css }}</style> where CSS inlining
// into attributes is not available.
func EmailCSS(path string) func() template.HTML {
	data, _ := os.ReadFile(path)
	content := template.HTML(string(data))
	return func() template.HTML { return content }
}
