package main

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

func TestContactTemplateEscapesValuesAndDisablesPreview(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/pages/contact-demo.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("page").Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		form map[string]any
		want string
	}{
		{map[string]any{"Preview": true}, "Formularversand ist in der Vorschau deaktiviert"},
		{map[string]any{"Token": "token", "Values": url.Values{"name": {"<script>"}}, "Errors": map[string]string{}}, "&lt;script&gt;"},
	} {
		var output bytes.Buffer
		if err := view.ExecuteTemplate(&output, "content", map[string]any{"Form": tt.form, "Controller": map[string]any{}}); err != nil {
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

func TestContactFormValidationAndCreation(t *testing.T) {
	objects := &formObjectsFake{}
	request := site.FormRequest{Objects: objects, RequestPath: "/kontakt", Values: url.Values{
		"name": {"Test"}, "email": {"test@example.test"}, "message": {"Hello"},
	}}
	result, err := contactForm(context.Background(), request)
	if err != nil || len(objects.Created) != 1 || result.Redirect != "/kontakt?submitted=1" ||
		objects.Created[0].ClassKey != "demo_contact" {
		t.Fatalf("result = %+v, objects = %+v, error %v", result, objects.Created, err)
	}
	// ReferenceCMS-style flow: folder by path and unique key.
	if len(objects.Folders) != 1 || objects.Folders[0] != "/kontaktanfragen" {
		t.Fatalf("folders = %v", objects.Folders)
	}
	if len(objects.Keys) != 1 || objects.Keys[0] != "kontakt" {
		t.Fatalf("keys = %v", objects.Keys)
	}
	request.Values.Set("email", "invalid")
	result, err = contactForm(context.Background(), request)
	if err != nil || result.Errors["email"] == "" || len(objects.Created) != 1 {
		t.Fatalf("invalid result = %+v, error %v", result, err)
	}
	request.Values.Set("email", "test@example.test")
	expected := errors.New("storage failed")
	objects.Err = expected
	if _, err := contactForm(context.Background(), request); !errors.Is(err, expected) {
		t.Fatalf("storage error = %v", err)
	}
}
