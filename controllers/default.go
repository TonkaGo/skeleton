// Package controllers holds the page controllers of the project —
// ReferenceCMS style: one struct per area, one method per action, and the
// view follows the action by convention (site/documents/<action>.html).
// Values reach the template as .Controller; forms live in the paired
// <Action>Form method and are wired by the core (errors redisplay,
// redirect, flash).
package controllers

import (
	"context"
	"strings"

	"github.com/tonkago/tonkago/site"

	"github.com/TonkaGo/skeleton/controllers/sitekit"
)

// Default serves the simple pages of the site
// DefaultController): every action renders its conventional view.
type Default struct{ sitekit.Frontend }

// Home renders site/documents/home.html.
func (Default) Home(ctx context.Context, r site.DocumentRequest) (sitekit.Out, error) {
	return sitekit.Out{}, nil
}

// Default renders site/documents/default.html.
func (Default) Default(ctx context.Context, r site.DocumentRequest) (sitekit.Out, error) {
	return sitekit.Out{}, nil
}

// Demo renders site/documents/demo.html and passes the query
// parameter as a value to the view (render(..., ['variant' => ...])).
func (Default) Demo(ctx context.Context, r site.DocumentRequest) (sitekit.Out, error) {
	return sitekit.Out{"variant": r.Query.Get("variant")}, nil
}

// EditablesTest renders site/documents/editables-test.html.
func (Default) EditablesTest(ctx context.Context, r site.DocumentRequest) (sitekit.Out, error) {
	return sitekit.Out{}, nil
}

// Contact shows the contact form (GET) and processes it (POST) — one
// action family, like ReferenceCMS's ContactController.defaultAction: the
// paired ContactForm method validates, stores and confirms.
type Contact struct{ sitekit.Frontend }

// Contact renders site/documents/contact.html. The form values and
// field errors arrive in the template via .Form.
func (Contact) Contact(ctx context.Context, r site.DocumentRequest) (sitekit.Out, error) {
	return sitekit.Out{}, nil
}

// ContactForm validates the submission and confirms with a flash.
// For the full ReferenceCMS contact flow the host hands the form the
// services it needs: r.Objects (EnsureFolder/UniqueKey/Create for the
// ContactForm object) and r.Email (Send with a studio email document).
func (Contact) ContactForm(ctx context.Context, r site.DocumentFormRequest) (site.FormResult, error) {
	email := strings.TrimSpace(r.Values.Get("email"))
	message := strings.TrimSpace(r.Values.Get("message"))
	errors := map[string]string{}
	if email == "" {
		errors["email"] = "Bitte eine E-Mail-Adresse angeben."
	}
	if message == "" {
		errors["message"] = "Bitte eine Nachricht angeben."
	}
	if len(errors) > 0 {
		return site.FormResult{Errors: errors}, nil
	}
	// Versand an ein Studio-E-Mail-Dokument (Mailpit fängt lokal):
	// _, err := r.Email.Send(ctx, site.EmailMessage{
	// 	DocumentID: <email document id>, Recipients: []string{email},
	// 	Data: map[string]any{"email": email, "message": message},
	// })
	return site.FormResult{Flash: "Danke! Ihre Nachricht wurde übernommen."}, nil
}
