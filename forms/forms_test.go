package forms

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/tonkago/tonkago/site"
)

var surveySpec = Spec{
	Fields: []Field{
		{Name: "name", Label: "Name", Type: TypeText, Required: true, Max: 100},
		{Name: "email", Label: "E-Mail", Type: TypeEmail, Required: true},
		{Name: "rating", Label: "Bewertung", Type: TypeNumber, Required: true, Min: 1, Max: 10},
		{Name: "topic", Label: "Thema", Type: TypeSelect, Required: true, Choices: []string{"support", "sales"}},
		{Name: "channel", Label: "Kanal", Type: TypeRadio, Choices: []string{"web", "phone"}},
		{Name: "features", Label: "Funktionen", Type: TypeMultiselect, Required: true, Choices: []string{"a", "b", "c"}, Max: 2},
		{Name: "visited", Label: "Besucht", Type: TypeCheckbox},
		{Name: "day", Label: "Tag", Type: TypeDate},
		{Name: "comment", Label: "Kommentar", Type: TypeTextarea, Max: 100},
	},
}

func mustParse(t *testing.T, values url.Values) Result {
	t.Helper()
	result := Parse(surveySpec, values)
	if !result.OK {
		t.Fatalf("parse rejected: %v", result.Errors)
	}
	return result
}

func TestParseAcceptsValidInput(t *testing.T) {
	result := mustParse(t, url.Values{
		"name":     {"Maria Müller"},
		"email":    {"maria@example.test"},
		"rating":   {"7"},
		"topic":    {"support"},
		"channel":  {"web"},
		"features": {"b", "a"},
		"visited":  {"1"},
		"day":      {"2026-12-08"},
		"comment":  {"Sehr gut."},
	})
	if result.Data["name"] != "Maria Müller" || result.Data["email"] != "maria@example.test" {
		t.Fatalf("text/email data: %v", result.Data)
	}
	if result.Data["rating"] != "7" {
		t.Fatalf("rating data: %v", result.Data)
	}
	if result.Data["features"] == nil {
		t.Fatalf("features missing")
	}
	multi, ok := result.Data["features"].([]any)
	if !ok || len(multi) != 2 {
		t.Fatalf("features = %v", result.Data["features"])
	}
	if result.Data["visited"] != true {
		t.Fatalf("visited = %v", result.Data["visited"])
	}
	if result.Data["day"] != "2026-12-08" {
		t.Fatalf("day = %v", result.Data["day"])
	}
	// Display values keep the submitted order for checkboxes.
	if result.Values["features"] != "a, b" {
		t.Fatalf("features display = %q", result.Values["features"])
	}
}

func TestParseFieldErrors(t *testing.T) {
	cases := map[string]url.Values{
		"required":  {"email": {"maria@example.test"}, "rating": {"5"}, "topic": {"support"}, "features": {"a"}},
		"email":     {"name": {"x"}, "email": {"not-a-mail"}, "rating": {"5"}, "topic": {"support"}, "features": {"a"}},
		"number":    {"name": {"x"}, "email": {"m@example.test"}, "rating": {"five"}, "topic": {"support"}, "features": {"a"}},
		"range":     {"name": {"x"}, "email": {"m@example.test"}, "rating": {"11"}, "topic": {"support"}, "features": {"a"}},
		"choice":    {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"hacked"}, "features": {"a"}},
		"multi_bad": {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"support"}, "features": {"a", "hacked"}},
		"multi_max": {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"support"}, "features": {"a", "b", "c"}},
		"multi_req": {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"support"}},
		"date":      {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"support"}, "features": {"a"}, "day": {"08.12.2026"}},
		"maxlen":    {"name": {"x"}, "email": {"m@example.test"}, "rating": {"5"}, "topic": {"support"}, "features": {"a"}, "comment": {string(make([]rune, 101))}},
	}
	for name, values := range cases {
		result := Parse(surveySpec, values)
		if result.OK {
			t.Fatalf("%s accepted", name)
		}
	}
	// Every error names its field and uses the label.
	result := Parse(surveySpec, url.Values{"rating": {"x"}, "features": {"z"}, "topic": {"nope"}})
	for _, field := range []string{"name", "email", "rating", "topic", "features"} {
		if _, ok := result.Errors[field]; !ok {
			t.Fatalf("missing error for %s: %v", field, result.Errors)
		}
	}
	if msg, ok := result.Errors["name"]; !ok || msg == "" || !strings.Contains(msg, "Name") {
		t.Fatalf("name error = %q", msg)
	}
}

func TestParseDefaultsAndOptionalFields(t *testing.T) {
	spec := Spec{Fields: []Field{
		{Name: "topic", Label: "Thema", Type: TypeSelect, Default: "default"},
		{Name: "note", Label: "Notiz", Type: TypeTextarea},
	}}
	result := Parse(spec, url.Values{"note": {"leer lassen"}})
	if !result.OK {
		t.Fatalf("optional-only parse rejected: %v", result.Errors)
	}
	if result.Data["topic"] != "default" {
		t.Fatalf("default topic = %v", result.Data["topic"])
	}
	if _, ok := result.Data["note"]; !ok {
		t.Fatalf("note missing: %v", result.Data)
	}
}

func TestBind(t *testing.T) {
	values := Bind(surveySpec, map[string]any{
		"name": "Maria", "rating": "7", "visited": true,
		"features": []any{"a", "c"}, "score": float64(3),
	})
	if values["name"] != "Maria" || values["rating"] != "7" {
		t.Fatalf("bind = %v", values)
	}
	if values["visited"] != "1" {
		t.Fatalf("visited bind = %q", values["visited"])
	}
	if values["features"] != "a, c" {
		t.Fatalf("features bind = %q", values["features"])
	}
	if _, ok := values["score"]; ok {
		t.Fatalf("unknown field bound: %v", values)
	}
}

type fakeObjects struct {
	site.ObjectReader
	folders    []string
	parentFor  map[string]int64
	keys       []string
	created    []site.NewObject
	published  []int64
	updates    map[int64]map[string]any
	deleted    []int64
	failUpdate error
	nextID     int64
}

func (f *fakeObjects) EnsureFolder(ctx context.Context, path string) (int64, error) {
	f.folders = append(f.folders, path)
	if id, ok := f.parentFor[path]; ok {
		return id, nil
	}
	f.nextID++
	f.parentFor[path] = f.nextID
	return f.nextID, nil
}

func (f *fakeObjects) UniqueKey(ctx context.Context, parentID *int64, base string) (string, error) {
	f.keys = append(f.keys, base)
	return base + "-1", nil
}

func (f *fakeObjects) Create(ctx context.Context, input site.NewObject) (site.CreatedObject, error) {
	f.created = append(f.created, input)
	f.nextID++
	return site.CreatedObject{ID: f.nextID, Key: input.Key, Path: "/" + input.Key}, nil
}

func (f *fakeObjects) Publish(ctx context.Context, id int64) error {
	f.published = append(f.published, id)
	return nil
}

func (f *fakeObjects) Unpublish(ctx context.Context, id int64) error { return nil }

func (f *fakeObjects) Update(ctx context.Context, id int64, data map[string]any) error {
	if f.failUpdate != nil {
		return f.failUpdate
	}
	f.updates[id] = data
	return nil
}

func (f *fakeObjects) Delete(ctx context.Context, id int64) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func TestSaveUsesFolderKeyAndPublish(t *testing.T) {
	objects := &fakeObjects{parentFor: map[string]int64{}}
	spec := Spec{
		Fields:     surveySpec.Fields,
		ClassKey:   "demo_survey",
		FolderPath: "/umfragen",
		KeyBase:    "umfrage",
		Published:  true,
	}
	result := mustParse(t, url.Values{
		"name": {"Maria"}, "email": {"m@example.test"}, "rating": {"5"},
		"topic": {"support"}, "features": {"a"},
	})
	created, err := Save(context.Background(), objects, spec, result)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("created = %+v", created)
	}
	if len(objects.folders) != 1 || objects.folders[0] != "/umfragen" {
		t.Fatalf("folders = %v", objects.folders)
	}
	if len(objects.keys) != 1 || objects.keys[0] != "umfrage" {
		t.Fatalf("keys = %v", objects.keys)
	}
	if len(objects.created) != 1 {
		t.Fatalf("created calls = %d", len(objects.created))
	}
	input := objects.created[0]
	if input.ClassKey != "demo_survey" || !input.Published {
		t.Fatalf("input = %+v", input)
	}
	if input.ParentID == nil || *input.ParentID == 0 {
		t.Fatalf("parent = %v", input.ParentID)
	}
	if objects.published != nil {
		t.Fatalf("explicit publish during create: %v", objects.published)
	}
}

func TestSaveRefusesFieldErrors(t *testing.T) {
	objects := &fakeObjects{}
	result := Parse(surveySpec, url.Values{})
	if _, err := Save(context.Background(), objects, Spec{ClassKey: "x"}, result); err == nil {
		t.Fatalf("save accepted field errors")
	}
	if len(objects.created) != 0 {
		t.Fatalf("created with errors: %v", objects.created)
	}
}

func TestUpdateWritesData(t *testing.T) {
	objects := &fakeObjects{updates: map[int64]map[string]any{}}
	result := mustParse(t, url.Values{
		"name": {"Maria"}, "email": {"m@example.test"}, "rating": {"5"},
		"topic": {"sales"}, "features": {"c"},
	})
	if err := Update(context.Background(), objects, 42, result); err != nil {
		t.Fatalf("update: %v", err)
	}
	if data, ok := objects.updates[42]; !ok || data["topic"] != "sales" {
		t.Fatalf("updates = %v", objects.updates)
	}
	objects.failUpdate = errors.New("denied")
	if err := Update(context.Background(), objects, 42, result); err == nil {
		t.Fatalf("update error swallowed")
	}
}

func TestActionsDispatch(t *testing.T) {
	submitCalled, updateCalled, deleteCalled := 0, 0, 0
	actions := Actions{
		Submit: func(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
			submitCalled++
			return site.FormResult{Redirect: "/"}, nil
		},
		Named: map[string]ActionFunc{
			"update": func(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
				updateCalled++
				return site.FormResult{Redirect: "/"}, nil
			},
			"delete": func(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
				deleteCalled++
				return site.FormResult{Redirect: "/"}, nil
			},
		},
	}
	run := func(values url.Values) site.FormResult {
		t.Helper()
		result, err := actions.Dispatch(context.Background(), site.DocumentFormRequest{Values: values})
		if err != nil {
			t.Fatalf("dispatch: %v", err)
		}
		return result
	}
	run(url.Values{})
	if submitCalled != 1 {
		t.Fatalf("submit called %d times", submitCalled)
	}
	run(url.Values{"action": {"update"}})
	if updateCalled != 1 {
		t.Fatalf("update called %d times", updateCalled)
	}
	run(url.Values{"action": {"delete"}})
	if deleteCalled != 1 {
		t.Fatalf("delete called %d times", deleteCalled)
	}
	// Unknown actions fall back to the default submit.
	run(url.Values{"action": {"hacked"}})
	if submitCalled != 2 {
		t.Fatalf("unknown action did not use the default: %d", submitCalled)
	}
}
