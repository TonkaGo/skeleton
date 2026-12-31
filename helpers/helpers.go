// Package helpers holds the template functions of this website.
package helpers

import "html/template"

// Funcs returns the functions by the name that templates use. For example
//
//	"shout": Shout,
//
// makes {{ .Document.Title | shout }} work. Controllers call helpers.Shout.
func Funcs() template.FuncMap {
	return template.FuncMap{}
}
