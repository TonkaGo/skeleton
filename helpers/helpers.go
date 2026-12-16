// Package helpers holds the project's template helpers: functions
// available in every template (pages, emails, bricks) as
// {{ name args… }} — the Twig-extension style: one file per helper
// area, registered centrally by Funcs() and wired into the binary
// in cmd/tonkago/main.go.
package helpers

import "html/template"

// Funcs returns all template helpers of the project. Add new
// helpers here (one entry per function, defined in this package);
// main.go registers the returned map. Service-backed helpers (like
// cronJobs) stay in main.go, where the services live.
func Funcs() template.FuncMap {
	return template.FuncMap{
		"year":  Year,
		"price": Price,
	}
}
