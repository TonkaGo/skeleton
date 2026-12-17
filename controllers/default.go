// Package controllers holds the page controllers of the project: one
// struct per area, one method per action. Only pages that need logic
// get an action — every document renders its template without one.
//
// Conventions (site.Actions):
//
//	func (Default) Home(c *site.Context) error   → key "default.home",
//	                                                view site/documents/home.html
//	func (Contact) ContactSubmit(c *site.FormContext) error
//	                                             → POST of "contact.contact"
//
// Values handed to c.Render arrive in the template as .Controller.
package controllers

import (
	"github.com/tonkago/tonkago/site"
)

// Default serves the general pages of the site.
type Default struct{ site.Controller }

// Home prepares the start page: the teaser count comes from a document
// property ("teaser_count", maintained in the studio), the page title
// from the document settings.
func (Default) Home(c *site.Context) error {
	return c.Render(site.Vars{
		"title":       c.Document.Title,
		"teaserCount": c.Document.Property("teaser_count"),
	})
}

// Demo shows the response controls of an action: a query parameter
// picks the variant, unknown variants answer 404 and the old name
// redirects permanently.
func (Default) Demo(c *site.Context) error {
	switch variant := c.Param("variant"); variant {
	case "", "light", "dark":
		return c.Render(site.Vars{"variant": variant})
	case "hell":
		return c.RedirectPermanent(c.Path + "?variant=light")
	default:
		return c.NotFound()
	}
}
