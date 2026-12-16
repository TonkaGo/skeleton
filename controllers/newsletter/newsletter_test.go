package newsletter

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/tonkago/tonkago/site"
)

type demoNewsletter struct {
	calls []site.NewsletterSubscription
	err   error
}

func (n *demoNewsletter) Subscribe(_ context.Context, input site.NewsletterSubscription) error {
	n.calls = append(n.calls, input)
	return n.err
}

func TestNewsletterDemoForm(t *testing.T) {
	t.Setenv("TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID", "42")
	sender := &demoNewsletter{}
	request := site.DocumentFormRequest{Newsletter: sender, RequestPath: "/newsletter", Values: url.Values{
		"email": {"subscriber@example.test"}, "consent": {"yes"},
	}}
	result, err := newsletterForm(context.Background(), request)
	if err != nil || result.Redirect != "/newsletter?requested=1" || len(sender.calls) != 1 ||
		sender.calls[0].ConsentText != newsletterDemoConsent || sender.calls[0].ConfirmationDocumentID != 42 {
		t.Fatalf("result = %+v, calls = %+v, error %v", result, sender.calls, err)
	}
	request.Values["consent"] = []string{"yes", "yes"}
	result, err = newsletterForm(context.Background(), request)
	if err != nil || result.Errors["consent"] == "" || len(sender.calls) != 1 {
		t.Fatalf("duplicate consent = %+v, %v", result, err)
	}
	request.Values.Set("consent", "yes")
	request.Values.Set("email", "invalid")
	result, err = newsletterForm(context.Background(), request)
	if err != nil || result.Errors["email"] == "" || len(sender.calls) != 1 {
		t.Fatalf("invalid email = %+v, %v", result, err)
	}
	request.Values.Set("email", "subscriber@example.test")
	t.Setenv("TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID", "")
	if _, err := newsletterForm(context.Background(), request); err == nil || len(sender.calls) != 1 {
		t.Fatal("missing confirmation document was not rejected")
	}
	t.Setenv("TONKAGO_NEWSLETTER_CONFIRM_DOCUMENT_ID", "42")
	expected := errors.New("send failed")
	sender.err = expected
	if _, err := newsletterForm(context.Background(), request); !errors.Is(err, expected) {
		t.Fatalf("subscription error = %v", err)
	}
}

func TestNewsletterDemoPreviewAndEscaping(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/documents/newsletter-demo.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("document").Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		form map[string]any
		want string
	}{
		{map[string]any{"Preview": true}, "Anmeldung ist in der Vorschau deaktiviert"},
		{map[string]any{"Token": "token", "Values": url.Values{"email": {"<script>"}}, "Errors": map[string]string{}}, "&lt;script&gt;"},
	} {
		var output bytes.Buffer
		if err := view.ExecuteTemplate(&output, "content", map[string]any{"Form": tt.form, "Controller": map[string]any{"ConsentText": newsletterDemoConsent}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), tt.want) || strings.Contains(output.String(), "<script>") {
			t.Fatalf("output = %q", output.String())
		}
		if tt.form["Preview"] == true && strings.Contains(output.String(), "<form") {
			t.Fatal("preview exposed a form")
		}
	}
}

func TestNewsletterConfirmationTemplate(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/emails/newsletter-confirm.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("email").Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	var preview bytes.Buffer
	if err := view.Execute(&preview, map[string]any{"Data": map[string]any{}}); err != nil || !strings.Contains(preview.String(), "beim Versand ergänzt") {
		t.Fatalf("preview = %q, %v", preview.String(), err)
	}
	var sent bytes.Buffer
	if err := view.Execute(&sent, map[string]any{"Data": map[string]any{"ConfirmationURL": "https://example.test/confirm?token=synthetic"}}); err != nil ||
		!strings.Contains(sent.String(), `href="https://example.test/confirm?token=synthetic"`) {
		t.Fatalf("email = %q, %v", sent.String(), err)
	}
}
