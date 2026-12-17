package controllers

import (
	"net/mail"

	"github.com/tonkago/tonkago/site"
)

// Contact shows the contact form (GET) and processes it (POST): the
// action Contact renders the page, ContactSubmit handles the POST after
// the core checked CSRF and spam protection.
type Contact struct{ site.Controller }

// Contact prefills the e-mail field from ?email=… (newsletter links).
func (Contact) Contact(c *site.Context) error {
	return c.Render(site.Vars{"email": c.Param("email")})
}

// ContactSubmit validates the submission. Field errors show the form
// again (values kept); success redirects back with a flash message.
// To send the message, use c.Email.Send with a studio e-mail document:
//
//	_, err := c.Email.Send(c, site.EmailMessage{DocumentID: 42,
//	    Recipients: []string{c.Field("email")},
//	    Data: map[string]any{"message": c.Field("message")}})
func (Contact) ContactSubmit(c *site.FormContext) error {
	if _, err := mail.ParseAddress(c.Field("email")); err != nil {
		c.Fail("email", "Bitte eine gültige E-Mail-Adresse angeben.")
	}
	if c.Field("message") == "" {
		c.Fail("message", "Bitte eine Nachricht angeben.")
	}
	if c.Failed() {
		return nil
	}
	c.Flash("Danke! Ihre Nachricht wurde übernommen.")
	return nil
}
