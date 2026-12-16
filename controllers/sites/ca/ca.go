// Package ca mirrors the reference CaDefaultController for the CA
// site: fixed-view actions plus a registration form, wired scoped
// to the site key "ca" via tonkago.WithSiteControllers. TonkaGo page
// controllers are read-only by contract, so the reference's
// login-wall redirects and write-on-GET side effects (display
// counters) intentionally have no equivalent here; persistence
// happens only through the form controller.
package ca

import (
	"context"
	"strings"

	"github.com/tonkago/tonkago/site"
)

func valueController(value string) site.DocumentController {
	return func(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
		return map[string]any{"Value": value}, nil
	}
}

func registrationPage(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
	return map[string]any{"Value": "registration"}, nil
}

// registrationForm validates name/e-mail and files the registration
// as a published object (folder by path, unique key, create) — the
// same flow the reference registration action uses. It needs the
// ca_registration class in the project (create it in the studio
// class editor with name/email fields).
func registrationForm(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	errs := map[string]string{}
	name := strings.TrimSpace(request.Values.Get("name"))
	email := strings.TrimSpace(request.Values.Get("email"))
	if name == "" {
		errs["name"] = "Name ist erforderlich."
	}
	if email == "" || !strings.Contains(email, "@") {
		errs["email"] = "Gültige E-Mail ist erforderlich."
	}
	if len(errs) > 0 {
		return site.FormResult{Errors: errs}, nil
	}
	folderID, err := request.Objects.EnsureFolder(ctx, "/ca-registrations")
	if err != nil {
		return site.FormResult{}, err
	}
	key, err := request.Objects.UniqueKey(ctx, &folderID, "registration")
	if err != nil {
		return site.FormResult{}, err
	}
	if _, err := request.Objects.Create(ctx, site.NewObject{
		ParentID:  &folderID,
		Key:       key,
		ClassKey:  "ca_registration",
		Published: true,
		Data:      map[string]any{"name": name, "email": email},
	}); err != nil {
		return site.FormResult{}, err
	}
	return site.FormResult{Redirect: request.RequestPath, Flash: "Danke! Deine Registrierung wurde gespeichert."}, nil
}

// Registrations returns the CA site's controller registrations
// (wire with tonkago.WithSiteControllers("ca", ca.Registrations())).
func Registrations() []site.Registration {
	return []site.Registration{
		{Key: "ca.home", Template: "site/documents/ca/home.html", View: "site/documents/ca/home.html", Controller: valueController("ca.home")},
		{Key: "ca.default", Template: "site/documents/ca/default.html", View: "site/documents/ca/default.html", Controller: valueController("ca.default")},
		{Key: "ca.tvslider", Template: "site/documents/ca/tvslider.html", View: "site/documents/ca/tvslider.html", Controller: valueController("ca.tvslider")},
		{Key: "ca.registration", Template: "site/documents/ca/registration.html", View: "site/documents/ca/registration.html", Controller: registrationPage, Form: registrationForm},
	}
}
