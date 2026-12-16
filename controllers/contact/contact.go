package contact

import (
	"context"
	"log/slog"

	"github.com/TonkaGo/skeleton/forms"
	"github.com/tonkago/tonkago/site"
)

// contactSpec mirrors the demo_contact class; the library validates,
// the controller only files the object (editor-style flow: folder by
// path, unique key, create).
var contactSpec = forms.Spec{
	Fields: []forms.Field{
		{Name: "name", Label: "Name", Type: forms.TypeText, Required: true, Max: 100},
		{Name: "email", Label: "E-Mail", Type: forms.TypeEmail, Required: true},
		{Name: "message", Label: "Nachricht", Type: forms.TypeTextarea, Required: true, Max: 2000},
	},
	ClassKey:   "demo_contact",
	FolderPath: "/kontaktanfragen",
	KeyBase:    "kontakt",
}

func contactPage(_ context.Context, request site.DocumentRequest) (map[string]any, error) {
	return map[string]any{"Submitted": request.Query.Get("submitted") == "1"}, nil
}

func contactForm(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	result := forms.ParseRequest(contactSpec, request)
	if !result.OK {
		return site.FormResult{Errors: result.Errors}, nil
	}
	if _, err := forms.Save(ctx, request.Objects, contactSpec, result); err != nil {
		slog.ErrorContext(ctx, "contact form save failed", "error", err)
		return site.FormResult{}, err
	}
	return site.FormResult{Redirect: request.RequestPath, Flash: "Danke! Deine Anfrage wurde gespeichert."}, nil
}

// Registrations returns this area's controller registrations for the
// project binary (see controllers/README.md).
func Registrations() []site.Registration {
	return []site.Registration{
		{Template: "site/documents/contact-demo.html", Controller: contactPage, Form: contactForm},
		{Template: "site/documents/demo-form.html", Controller: contactPage, Form: contactForm},
	}
}
