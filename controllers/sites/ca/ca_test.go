package ca

import (
	"context"
	"net/url"
	"testing"

	"github.com/TonkaGo/skeleton/controllers/controllerstest"
	"github.com/tonkago/tonkago/site"
)

func TestRegistrationFormValidationAndCreation(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	request := site.DocumentFormRequest{Objects: objects, RequestPath: "/ca/registration", Values: url.Values{
		"name": {"Maria"}, "email": {"maria@example.test"},
	}}
	result, err := registrationForm(context.Background(), request)
	if err != nil || len(objects.Created) != 1 || objects.Created[0].ClassKey != "ca_registration" ||
		result.Flash == "" || result.Redirect != "/ca/registration" {
		t.Fatalf("result = %+v, objects = %+v, error %v", result, objects.Created, err)
	}
	if len(objects.Folders) != 1 || objects.Folders[0] != "/ca-registrations" {
		t.Fatalf("folders = %v, want /ca-registrations", objects.Folders)
	}
	request.Values.Set("email", "invalid")
	result, err = registrationForm(context.Background(), request)
	if err != nil || result.Errors["email"] == "" || len(objects.Created) != 1 {
		t.Fatalf("invalid result = %+v, error %v", result, err)
	}
}

func TestRegistrationsKeys(t *testing.T) {
	regs := Registrations()
	want := []string{"ca.home", "ca.default", "ca.tvslider", "ca.registration"}
	if len(regs) != len(want) {
		t.Fatalf("registrations = %d, want %d", len(regs), len(want))
	}
	for i, reg := range regs {
		if reg.Key != want[i] || reg.View == "" || reg.Controller == nil {
			t.Fatalf("registration %d = %+v, want key %s with view+controller", i, reg, want[i])
		}
	}
	if regs[3].Form == nil {
		t.Fatal("ca.registration must carry the form controller")
	}
}
