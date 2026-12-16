package newsletter

import (
	"context"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"

	"github.com/tonkago/tonkago/site"
)

const newsletterDemoConsent = "Ich möchte den Newsletter erhalten und kann mich jederzeit abmelden."

func newsletterPage(_ context.Context, request site.DocumentRequest) (map[string]any, error) {
	return map[string]any{
		"Requested":   request.Query.Get("requested") == "1",
		"ConsentText": newsletterDemoConsent,
	}, nil
}

func newsletterForm(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	email := strings.TrimSpace(request.Values.Get("email"))
	fieldErrors := map[string]string{}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		fieldErrors["email"] = "Bitte eine gültige E-Mail-Adresse eingeben."
	}
	if values := request.Values["consent"]; len(values) != 1 || values[0] != "yes" {
		fieldErrors["consent"] = "Bitte der Anmeldung ausdrücklich zustimmen."
	}
	if len(fieldErrors) > 0 {
		return site.FormResult{Errors: fieldErrors}, nil
	}
	documentID, err := strconv.ParseInt(os.Getenv("TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID"), 10, 64)
	if err != nil || documentID < 1 {
		return site.FormResult{}, fmt.Errorf("TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID must identify a published confirmation email")
	}
	if request.Newsletter == nil {
		return site.FormResult{}, fmt.Errorf("newsletter subscription unavailable")
	}
	if err := request.Newsletter.Subscribe(ctx, site.NewsletterSubscription{
		Email: email, ConsentText: newsletterDemoConsent, ConfirmationDocumentID: documentID,
	}); err != nil {
		return site.FormResult{}, fmt.Errorf("request newsletter subscription: %w", err)
	}
	return site.FormResult{Redirect: request.RequestPath + "?requested=1"}, nil
}

// Registrations returns this area's controller registrations for the
// project binary (see controllers/README.md).
func Registrations() []site.Registration {
	return []site.Registration{
		{Template: "site/documents/newsletter-demo.html", Controller: newsletterPage, Form: newsletterForm},
	}
}
