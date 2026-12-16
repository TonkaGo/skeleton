package test

import (
	"context"
	"net/url"
	"testing"

	"github.com/tonkago/tonkago/site"
)

func TestRegistrations(t *testing.T) {
	regs := Registrations()
	if len(regs) != 4 {
		t.Fatalf("registrations = %d, want 4", len(regs))
	}
	for _, reg := range regs {
		if reg.Key == "" || reg.Controller == nil {
			t.Fatalf("registration %+v missing key/controller", reg)
		}
	}
}

func TestEchoAndGreetingControllers(t *testing.T) {
	ctx := context.Background()
	registry, err := site.NewRegistry(Registrations())
	if err != nil {
		t.Fatal(err)
	}
	data, err := registry.ExecuteResolved(ctx, "", "site/documents/default.html", "test.echo", site.DocumentRequest{})
	if err != nil || data["Value"] != "echo" {
		t.Fatalf("echo = %v, %v; want fixed param variant=echo", data, err)
	}
	data, err = registry.ExecuteResolved(ctx, "", "site/emails/newsletter.html", "test.email", site.DocumentRequest{
		Params: map[string]any{"name": "Maria"},
	})
	if err != nil || data["Greeting"] != "Hallo Maria" {
		t.Fatalf("greeting = %v, %v; want Hallo Maria", data, err)
	}
}

func TestFormSubmitValidation(t *testing.T) {
	result, err := formSubmit(context.Background(), site.DocumentFormRequest{
		RequestPath: "/test",
		Values:      url.Values{},
	})
	if err != nil || result.Errors["name"] == "" {
		t.Fatalf("empty form = %+v, %v; want name error", result, err)
	}
	result, err = formSubmit(context.Background(), site.DocumentFormRequest{
		RequestPath: "/test",
		Values:      url.Values{"name": {"Maria"}},
	})
	if err != nil || result.Flash == "" || result.Redirect != "/test" {
		t.Fatalf("valid form = %+v, %v; want flash + redirect", result, err)
	}
}
