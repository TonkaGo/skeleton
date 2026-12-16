package survey

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/TonkaGo/skeleton/forms"
	"github.com/tonkago/tonkago/site"
)

// surveySpec mirrors the demo_survey class; every supported field type
// appears once. Entries go live right away (Published true) so the
// list below shows them.
var surveySpec = forms.Spec{
	Fields: []forms.Field{
		{Name: "name", Label: "Name", Type: forms.TypeText, Required: true, Max: 100},
		{Name: "email", Label: "E-Mail", Type: forms.TypeEmail, Required: true},
		{Name: "rating", Label: "Bewertung (1-10)", Type: forms.TypeNumber, Required: true, Min: 1, Max: 10},
		{Name: "visit", Label: "Besuchsdatum", Type: forms.TypeDate},
		{Name: "topic", Label: "Thema", Type: forms.TypeSelect, Required: true, Choices: []string{"qualitaet", "service", "sortiment"}},
		{Name: "channel", Label: "Bevorzugter Kanal", Type: forms.TypeRadio, Choices: []string{"web", "lokal", "telefon"}},
		{Name: "features", Label: "Interessante Bereiche", Type: forms.TypeMultiselect, Choices: []string{"kaffee", "equipment", "workshops"}, Max: 2},
		{Name: "visited", Label: "Ich war schon Kunde", Type: forms.TypeCheckbox},
		{Name: "message", Label: "Kommentar", Type: forms.TypeTextarea, Max: 1000},
	},
	ClassKey:   "demo_survey",
	FolderPath: "/umfragen",
	KeyBase:    "umfrage",
	Published:  true,
}

// surveyActions: one template, three buttons (editor-style object
// management from the view controller: create, update, delete).
var surveyActions = forms.Actions{
	Field: "action",
	Submit: func(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
		return surveyCreate(ctx, request)
	},
	Named: map[string]forms.ActionFunc{
		"update": surveyUpdate,
		"delete": surveyDelete,
	},
}

func surveyPage(ctx context.Context, request site.DocumentRequest) (map[string]any, error) {
	page, err := request.Objects.List(ctx, site.ObjectFilter{
		ClassKey: surveySpec.ClassKey, Order: "created desc", PerPage: 20,
	})
	if err != nil {
		return nil, fmt.Errorf("list survey entries: %w", err)
	}
	data := map[string]any{"Entries": page}
	// Edit prefill: an entry loaded by id is bound into the form
	// values (the template renders it into the same form).
	if raw := request.Query.Get("edit"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			object, err := request.Objects.ByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("load survey entry: %w", err)
			}
			if object != nil && object.ClassKey == surveySpec.ClassKey {
				data["Editing"] = object
				data["EditValues"] = forms.Bind(surveySpec, object.Data)
			}
		}
	}
	return data, nil
}

func surveyCreate(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	result := forms.ParseRequest(surveySpec, request)
	if !result.OK {
		return site.FormResult{Errors: result.Errors}, nil
	}
	created, err := forms.Save(ctx, request.Objects, surveySpec, result)
	if err != nil {
		slog.ErrorContext(ctx, "survey save failed", "error", err)
		return site.FormResult{}, err
	}
	if err := sendSurveyConfirmation(ctx, request, result, created.ID); err != nil {
		return site.FormResult{}, err
	}
	return site.FormResult{Redirect: request.RequestPath, Flash: "Danke für deine Teilnahme! Die Bestätigung ist unterwegs."}, nil
}

func surveyUpdate(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	id, err := strconv.ParseInt(request.Values.Get("id"), 10, 64)
	if err != nil || id < 1 {
		return site.FormResult{}, fmt.Errorf("update requires a valid id")
	}
	result := forms.ParseRequest(surveySpec, request)
	if !result.OK {
		return site.FormResult{Errors: result.Errors}, nil
	}
	if err := forms.Update(ctx, request.Objects, id, result); err != nil {
		slog.ErrorContext(ctx, "survey update failed", "error", err)
		return site.FormResult{}, err
	}
	if err := request.Objects.Publish(ctx, id); err != nil {
		return site.FormResult{}, fmt.Errorf("publish survey entry %d: %w", id, err)
	}
	return site.FormResult{Redirect: request.RequestPath, Flash: "Eintrag aktualisiert."}, nil
}

func surveyDelete(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	id, err := strconv.ParseInt(request.Values.Get("id"), 10, 64)
	if err != nil || id < 1 {
		return site.FormResult{}, fmt.Errorf("delete requires a valid id")
	}
	if err := request.Objects.Delete(ctx, id); err != nil {
		slog.ErrorContext(ctx, "survey delete failed", "error", err)
		return site.FormResult{}, fmt.Errorf("delete survey entry %d: %w", id, err)
	}
	return site.FormResult{Redirect: request.RequestPath, Flash: "Eintrag in den Papierkorb verschoben."}, nil
}

// sendSurveyConfirmation sends the configured confirmation email
// document to the participant; an optional operator address rides
// along as Bcc (envelope only).
func sendSurveyConfirmation(ctx context.Context, request site.DocumentFormRequest, result forms.Result, entryID int64) error {
	if request.Email == nil {
		return nil
	}
	documentID, err := strconv.ParseInt(os.Getenv("TONKAGO_SURVEY_CONFIRM_DOCUMENT_ID"), 10, 64)
	if err != nil || documentID < 1 {
		// Without a configured document the demo skips the mail.
		slog.InfoContext(ctx, "survey confirmation email skipped (no document id)")
		return nil
	}
	data := map[string]any{"Name": result.Data["name"], "EntryID": strconv.FormatInt(entryID, 10)}
	recipients := []string{result.Data["email"].(string)}
	var bcc []string
	if operator := os.Getenv("TONKAGO_SURVEY_BCC"); operator != "" {
		bcc = []string{operator}
	}
	if _, err := request.Email.Send(ctx, site.EmailMessage{
		DocumentID: documentID, Recipients: recipients, Bcc: bcc, Data: data,
	}); err != nil {
		return fmt.Errorf("send survey confirmation: %w", err)
	}
	return nil
}

// Registrations returns this area's controller registrations for the
// project binary (see controllers/README.md).
func Registrations() []site.Registration {
	return []site.Registration{
		{Template: "site/documents/survey-demo.html", Controller: surveyPage, Form: surveyActions.Dispatch},
	}
}
