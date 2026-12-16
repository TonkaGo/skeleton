// Package test holds small test controllers for local verification
// of the document-controller selection (settings dropdown), fixed
// views/params and email personalization. They are examples only —
// remove or replace them in a real project.
package test

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonkago/tonkago/site"
)

func valueController(value string) site.DocumentController {
	return func(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
		return map[string]any{"Value": value}, nil
	}
}

// echoController surfaces the registration's fixed params (variant)
// as the controller value — visible proof that Params reach the
// controller and its result reaches the template as .Controller.
func echoController(_ context.Context, request site.DocumentRequest) (map[string]any, error) {
	variant, _ := request.Params["variant"].(string)
	if variant == "" {
		variant = "test.echo"
	}
	return map[string]any{"Value": variant}, nil
}

// greetingController personalizes from the recipient data the mail
// renderer passes as Params (newsletter sending/preview).
func greetingController(_ context.Context, request site.DocumentRequest) (map[string]any, error) {
	name, _ := request.Params["name"].(string)
	if strings.TrimSpace(name) == "" {
		name = "Gast"
	}
	return map[string]any{"Greeting": "Hallo " + name}, nil
}

// formSubmit is a minimal form controller demo: validate a name
// field, then confirm via flash (no persistence — wire a class and
// request.Objects.Create for real submissions, like contact/).
func formSubmit(_ context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	name := strings.TrimSpace(request.Values.Get("name"))
	if name == "" {
		return site.FormResult{Errors: map[string]string{"name": "Name ist erforderlich."}}, nil
	}
	return site.FormResult{
		Redirect: request.RequestPath,
		Flash:    fmt.Sprintf("Danke! Deine Anfrage wurde von test.form angenommen."),
	}, nil
}

// Registrations returns the test controller registrations wired by
// the skeleton main for local verification.
func Registrations() []site.Registration {
	return []site.Registration{
		{Key: "test.home", Template: "site/documents/default.html", View: "site/documents/default.html", Controller: valueController("test.home")},
		{Key: "test.echo", Template: "site/documents/default.html", View: "site/documents/default.html", Params: map[string]any{"variant": "echo"}, Controller: echoController},
		{Key: "test.form", Template: "site/documents/default.html", Controller: valueController("test.form"), Form: formSubmit},
		{Key: "test.email", Template: "site/documents/default.html", Controller: greetingController},
	}
}
