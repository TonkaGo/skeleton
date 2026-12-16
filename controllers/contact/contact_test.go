package contact

import (
	"bytes"
	"context"
	"errors"
	"github.com/TonkaGo/skeleton/controllers/controllerstest"
	"html/template"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/tonkago/tonkago"
	"github.com/tonkago/tonkago/site"
)

func TestContactTemplateEscapesValuesAndDisablesPreview(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/documents/contact-demo.html")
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
		{map[string]any{"Preview": true, "Values": url.Values{}, "Errors": map[string]string{}}, "disabled"},
		{map[string]any{"Token": "token", "Values": url.Values{"name": {"<script>"}}, "Errors": map[string]string{}}, "&lt;script&gt;"},
	} {
		var output bytes.Buffer
		if err := view.ExecuteTemplate(&output, "content", map[string]any{"Form": tt.form, "Controller": map[string]any{}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), tt.want) || strings.Contains(output.String(), "<script>") {
			t.Fatalf("output = %q", output.String())
		}
		if tt.form["Preview"] == true && !strings.Contains(output.String(), "<form") {
			t.Fatal("preview hid the form")
		}
		if tt.form["Preview"] == true && !strings.Contains(output.String(), "disabled") {
			t.Fatal("preview submit not disabled")
		}
		if tt.form["Preview"] == true && strings.Contains(output.String(), "Vorschau:") {
			t.Fatal("preview hint must not render")
		}
	}
}

// fakeDocRender stands in for the edit-mode document view (methods
// with the same signatures the template uses).
type fakeDocRender struct{}

func (fakeDocRender) Editable() fakeDocEditables { return fakeDocEditables{} }
func (fakeDocRender) Editmode() bool             { return false }

type fakeDocEditables struct{}

func (fakeDocEditables) Input(string, ...map[string]any) string    { return "" }
func (fakeDocEditables) Wysiwyg(string, ...map[string]any) string  { return "" }
func (fakeDocEditables) Textarea(string, ...map[string]any) string { return "" }
func (fakeDocEditables) Link(string, ...map[string]any) string     { return "" }
func (fakeDocEditables) Image(string, ...map[string]any) string    { return "" }
func (fakeDocEditables) Select(string, ...map[string]any) string   { return "" }
func (fakeDocEditables) Area(string) string                        { return "" }
func (fakeDocEditables) Value(string) any                          { return "" }

func TestDemoFormTemplateCombinesEditablesAndForm(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/documents/demo-form.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("document").Funcs(tonkago.TemplateFuncs()).Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	// Preview: the form stays visible with a disabled submit (no token).
	var preview bytes.Buffer
	if err := view.ExecuteTemplate(&preview, "content", map[string]any{
		"Form": map[string]any{"Preview": true, "Values": url.Values{}, "Errors": map[string]string{}}, "Doc": fakeDocRender{}, "Controller": map[string]any{},
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preview.String(), "<form") {
		t.Fatalf("preview hid the form: %s", preview.String())
	}
	if !strings.Contains(preview.String(), "disabled") {
		t.Fatalf("preview submit not disabled: %s", preview.String())
	}
	if strings.Contains(preview.String(), "Vorschau:") {
		t.Fatalf("preview hint must not render: %s", preview.String())
	}
	// Live render: form with token and flash area.
	var live bytes.Buffer
	if err := view.ExecuteTemplate(&live, "content", map[string]any{
		"Form": map[string]any{"Token": "t", "Values": url.Values{}, "Errors": map[string]string{}},
		"Doc":  fakeDocRender{}, "Controller": map[string]any{},
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"name=\"_csrf\"", "name=\"name\"", "name=\"message\"", "Absenden"} {
		if !strings.Contains(live.String(), want) {
			t.Fatalf("form missing %q: %s", want, live.String())
		}
	}
}

func TestContactFormValidationAndCreation(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	request := site.DocumentFormRequest{Objects: objects, RequestPath: "/kontakt", Values: url.Values{
		"name": {"Test"}, "email": {"test@example.test"}, "message": {"Hello"},
	}}
	result, err := contactForm(context.Background(), request)
	if err != nil || len(objects.Created) != 1 || result.Redirect != "/kontakt" || result.Flash == "" ||
		objects.Created[0].ClassKey != "demo_contact" {
		t.Fatalf("result = %+v, objects = %+v, error %v", result, objects.Created, err)
	}
	// editor-style flow: folder by path and unique key.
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
