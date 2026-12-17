package controllers

import (
	"context"
	"net/url"
	"testing"

	"github.com/tonkago/tonkago/site"
)

func registration(t *testing.T, key string) site.Registration {
	t.Helper()
	registrations, err := site.Actions(Default{}, Contact{})
	if err != nil {
		t.Fatal(err)
	}
	for _, registration := range registrations {
		if registration.Key == key {
			return registration
		}
	}
	t.Fatalf("%s not registered", key)
	return site.Registration{}
}

func TestDemoVariants(t *testing.T) {
	demo := registration(t, "default.demo")
	response := site.NewResponse()
	values, err := demo.Controller(context.Background(), site.DocumentRequest{Query: url.Values{"variant": {"dark"}}, Response: response})
	if err != nil || values["variant"] != "dark" || response.Handled() {
		t.Fatalf("dark: %v %v", values, err)
	}
	response = site.NewResponse()
	_, _ = demo.Controller(context.Background(), site.DocumentRequest{Path: "/demo", Query: url.Values{"variant": {"hell"}}, Response: response})
	if target, status, ok := response.RedirectTarget(); !ok || target != "/demo?variant=light" || status != 301 {
		t.Fatalf("redirect: %q %d", target, status)
	}
	response = site.NewResponse()
	_, _ = demo.Controller(context.Background(), site.DocumentRequest{Query: url.Values{"variant": {"x"}}, Response: response})
	if !response.IsNotFound() {
		t.Fatal("unknown variant must be 404")
	}
}

func TestContactSubmit(t *testing.T) {
	contact := registration(t, "contact.contact")
	result, err := contact.Form(context.Background(), site.DocumentFormRequest{Values: url.Values{"email": {"kein-mail"}}})
	if err != nil || result.Errors["email"] == "" || result.Errors["message"] == "" {
		t.Fatalf("invalid submission accepted: %+v", result)
	}
	result, _ = contact.Form(context.Background(), site.DocumentFormRequest{Values: url.Values{"email": {"a@example.com"}, "message": {"Hallo"}}})
	if len(result.Errors) != 0 || result.Flash == "" {
		t.Fatalf("valid submission rejected: %+v", result)
	}
}
