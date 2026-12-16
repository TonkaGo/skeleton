package survey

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

type surveyReader struct {
	controllerstest.Objects
}

type mailsFake struct {
	messages []site.EmailMessage
	err      error
}

func (m *mailsFake) Send(_ context.Context, message site.EmailMessage) (site.EmailReceipt, error) {
	m.messages = append(m.messages, message)
	return site.EmailReceipt{LogID: 1}, m.err
}

func TestSurveyTemplateRendersFormAndActions(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/documents/survey-demo.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("document").Funcs(tonkago.TemplateFuncs()).Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	controller := map[string]any{
		"Entries":    site.ObjectPage{},
		"Editing":    map[string]any{"ID": "7"},
		"EditValues": map[string]string{},
	}
	var output bytes.Buffer
	if err := view.ExecuteTemplate(&output, "content", map[string]any{
		"Form":       map[string]any{"Token": "t", "Values": url.Values{}, "Errors": map[string]string{}},
		"Controller": controller,
	}); err != nil {
		t.Fatal(err)
	}
	page := output.String()
	for _, want := range []string{
		"name=\"action\" value=\"update\"", "name=\"action\" value=\"delete\"",
		"name=\"topic\"", "type=\"number\"", "type=\"date\"", "name=\"features\"",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("template missing %q: %s", want, page)
		}
	}
	// Preview keeps the form visible but disables every submit button.
	var preview bytes.Buffer
	if err := view.ExecuteTemplate(&preview, "content", map[string]any{
		"Form":       map[string]any{"Token": "", "Values": url.Values{}, "Errors": map[string]string{}, "Preview": true},
		"Controller": controller,
	}); err != nil {
		t.Fatal(err)
	}
	previewPage := preview.String()
	if !strings.Contains(previewPage, "<form") {
		t.Fatalf("preview hid the form")
	}
	if strings.Count(previewPage, "disabled") < 2 {
		t.Fatalf("preview did not disable both buttons: %s", previewPage)
	}
	if strings.Contains(previewPage, "Vorschau:") {
		t.Fatalf("preview hint must not render")
	}
}

func TestSurveyCreatePublishesAndConfirms(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	mails := &mailsFake{}
	request := site.DocumentFormRequest{
		Objects: objects, Email: mails, RequestPath: "/umfrage-demo",
		Values: url.Values{
			"name": {"Maria"}, "email": {"maria@example.test"}, "rating": {"8"},
			"topic": {"qualitaet"}, "features": {"kaffee"}, "visited": {"1"},
		},
	}
	result, err := surveyActions.Dispatch(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(objects.Created) != 1 || !objects.Created[0].Published {
		t.Fatalf("created = %+v", objects.Created)
	}
	if !strings.HasPrefix(objects.Created[0].Key, "umfrage") || objects.Created[0].ClassKey != "demo_survey" {
		t.Fatalf("key/class = %+v", objects.Created[0])
	}
	// editor-style: folder by path, unique key, flash message.
	if len(objects.Folders) != 1 || objects.Folders[0] != "/umfragen" || len(objects.Keys) != 1 {
		t.Fatalf("folders/keys = %v / %v", objects.Folders, objects.Keys)
	}
	if result.Flash == "" || result.Redirect != "/umfrage-demo" {
		t.Fatalf("result = %+v", result)
	}
}

func TestSurveyUpdateAndDelete(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	update := site.DocumentFormRequest{Objects: objects, RequestPath: "/umfrage-demo", Values: url.Values{
		"action": {"update"}, "id": {"7"},
		"name": {"Maria"}, "email": {"maria@example.test"}, "rating": {"9"}, "topic": {"service"},
	}}
	result, err := surveyActions.Dispatch(context.Background(), update)
	if err != nil {
		t.Fatal(err)
	}
	data, ok := objects.Updates[7]
	if !ok || data["name"] != "Maria" {
		t.Fatalf("updates = %v", objects.Updates)
	}
	if len(objects.Published) != 1 || objects.Published[0] != 7 {
		t.Fatalf("published = %v", objects.Published)
	}
	if result.Flash == "" {
		t.Fatalf("no flash after update")
	}
	del := site.DocumentFormRequest{Objects: objects, RequestPath: "/umfrage-demo", Values: url.Values{
		"action": {"delete"}, "id": {"7"},
	}}
	if _, err := surveyActions.Dispatch(context.Background(), del); err != nil {
		t.Fatal(err)
	}
	if len(objects.Deleted) != 1 || objects.Deleted[0] != 7 {
		t.Fatalf("deleted = %v", objects.Deleted)
	}
	// Without an id the action fails loudly.
	bad := site.DocumentFormRequest{Objects: objects, Values: url.Values{"action": {"delete"}}}
	if _, err := surveyActions.Dispatch(context.Background(), bad); err == nil {
		t.Fatalf("delete without id accepted")
	}
}

func TestSurveyValidationErrorsBlockActions(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	request := site.DocumentFormRequest{Objects: objects, Values: url.Values{
		"action": {"update"}, "id": {"7"}, "email": {"nope"},
	}}
	result, err := surveyActions.Dispatch(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.Errors["email"] == "" || len(objects.Updates) != 0 {
		t.Fatalf("errors = %v, updates = %v", result.Errors, objects.Updates)
	}
}

func TestSurveyPageListsAndPrefills(t *testing.T) {
	objects := &surveyReader{}
	data, err := surveyPage(context.Background(), site.DocumentRequest{Objects: objects})
	if err != nil {
		t.Fatal(err)
	}
	entries, ok := data["Entries"].(site.ObjectPage)
	if !ok || entries.Items[0].Key != "example" {
		t.Fatalf("entries = %#v", data["Entries"])
	}
	if objects.Filter.ClassKey != "demo_survey" {
		t.Fatalf("filter = %#v", objects.Filter)
	}
}

func TestSurveyConfirmationMailConfigured(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	mails := &mailsFake{}
	t.Setenv("TONKAGO_SURVEY_CONFIRM_DOCUMENT_ID", "55")
	t.Setenv("TONKAGO_SURVEY_BCC", "operator@example.test")
	request := site.DocumentFormRequest{
		Objects: objects, Email: mails, RequestPath: "/umfrage-demo",
		Values: url.Values{
			"name": {"Maria"}, "email": {"maria@example.test"}, "rating": {"5"}, "topic": {"qualitaet"},
		},
	}
	if _, err := surveyActions.Dispatch(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if len(mails.messages) != 1 {
		t.Fatalf("messages = %v", mails.messages)
	}
	message := mails.messages[0]
	if message.DocumentID != 55 || len(message.Recipients) != 1 || message.Recipients[0] != "maria@example.test" {
		t.Fatalf("message = %+v", message)
	}
	if len(message.Bcc) != 1 || message.Bcc[0] != "operator@example.test" {
		t.Fatalf("bcc = %v", message.Bcc)
	}
}

func TestSurveyConfirmationMailWithoutConfig(t *testing.T) {
	objects := &controllerstest.FormObjects{}
	mails := &mailsFake{}
	os.Unsetenv("TONKAGO_SURVEY_CONFIRM_DOCUMENT_ID")
	request := site.DocumentFormRequest{
		Objects: objects, Email: mails, RequestPath: "/umfrage-demo",
		Values: url.Values{
			"name": {"Maria"}, "email": {"maria@example.test"}, "rating": {"5"}, "topic": {"qualitaet"},
		},
	}
	result, err := surveyActions.Dispatch(context.Background(), request)
	if err != nil {
		t.Fatalf("missing mail config must not fail the submission: %v", err)
	}
	if result.Flash == "" || len(mails.messages) != 0 {
		t.Fatalf("result = %+v, mails = %v", result, mails.messages)
	}
	// A failing SMTP send surfaces as an error (the submission already
	// happened; the retry semantics follow the core contract).
	objects.Err = nil
	mails.err = errors.New("smtp down")
	t.Setenv("TONKAGO_SURVEY_CONFIRM_DOCUMENT_ID", "55")
	if _, err := surveyActions.Dispatch(context.Background(), request); err == nil {
		t.Fatalf("smtp error swallowed")
	}
}
