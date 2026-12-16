// Package forms is the project-side form library: field definitions in
// Go, parsing and validation of protected form posts and editor-style
// object helpers (folder by path, unique keys, save/update). The core
// supplies the transport (CSRF, rate limit, redisplay, redirect); this
// package turns submitted values into validated object data.
package forms

import (
	"context"
	"fmt"
	"net/mail"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonkago/tonkago/site"
)

// Type is one supported form field type.
type Type string

const (
	TypeText        Type = "text"
	TypeEmail       Type = "email"
	TypeTextarea    Type = "textarea"
	TypeNumber      Type = "number"
	TypeSelect      Type = "select"
	TypeRadio       Type = "radio"
	TypeCheckbox    Type = "checkbox"    // single boolean checkbox
	TypeMultiselect Type = "multiselect" // checkbox group, multiple values
	TypeDate        Type = "date"
)

// Field describes one form field. Min and Max mean runes for text and
// textarea, a numeric range for number, and a value-count range for
// multiselect.
type Field struct {
	Name     string
	Label    string
	Type     Type
	Required bool
	Min      int
	Max      int
	Choices  []string
	Default  string
}

// Spec describes a form and, optionally, where submissions are stored.
// Published false keeps created objects unpublished (the core default).
type Spec struct {
	Fields []Field

	// Store is optional; Save uses it to file submissions under a
	// editor-style folder with a unique key.
	ClassKey   string
	FolderPath string
	KeyBase    string
	Published  bool
}

// Result carries parsed values for the controller: Data is ready for
// site.NewObject.Data, Values holds normalized display strings and
// Errors the per-field messages (also readable in templates).
type Result struct {
	OK     bool
	Data   map[string]any
	Values map[string]string
	Errors map[string]string
}

// Parse validates submitted values against the spec. It is pure: no
// I/O, no object writes; the controller decides what happens with the
// result.
func Parse(spec Spec, values url.Values) Result {
	result := Result{
		Data:   map[string]any{},
		Values: map[string]string{},
		Errors: map[string]string{},
	}
	for _, field := range spec.Fields {
		raw := values[field.Name]
		display, data, message := parseField(field, raw)
		if message != "" {
			result.Errors[field.Name] = message
			continue
		}
		if data != nil {
			result.Data[field.Name] = data
		}
		if display != "" {
			result.Values[field.Name] = display
		}
	}
	result.OK = len(result.Errors) == 0
	return result
}

// parseField returns (display, data, error message) for one field.
func parseField(field Field, raw []string) (string, any, string) {
	switch field.Type {
	case TypeCheckbox:
		checked := false
		if len(raw) > 0 && isTruthy(raw[len(raw)-1]) {
			checked = true
		}
		return "", checked, ""
	case TypeMultiselect:
		return parseMultiField(field, raw)
	default:
		value := ""
		if len(raw) > 0 {
			value = strings.TrimSpace(raw[len(raw)-1])
		}
		if value == "" && field.Default != "" {
			value = field.Default
		}
		return parseSingleField(field, value)
	}
}

func parseSingleField(field Field, value string) (string, any, string) {
	switch field.Type {
	case TypeEmail:
		if value == "" {
			if field.Required {
				return "", nil, requiredMessage(field)
			}
			return "", "", ""
		}
		address, err := mail.ParseAddress(value)
		if err != nil || address.Address != value || len(value) > 254 {
			return value, nil, fmt.Sprintf("Bitte eine gültige E-Mail-Adresse eingeben (%s).", field.Label)
		}
		return value, value, ""
	case TypeNumber:
		if value == "" {
			if field.Required {
				return "", nil, requiredMessage(field)
			}
			return "", "", ""
		}
		parsed, ok := parseNumber(value)
		if !ok {
			return value, nil, fmt.Sprintf("Bitte eine Zahl eingeben (%s).", field.Label)
		}
		if (field.Min != 0 || field.Max != 0) && (parsed < float64(field.Min) || parsed > float64(field.Max)) {
			return value, nil, fmt.Sprintf("Bitte einen Wert zwischen %d und %d eingeben (%s).", field.Min, field.Max, field.Label)
		}
		return value, value, ""
	case TypeDate:
		if value == "" {
			if field.Required {
				return "", nil, requiredMessage(field)
			}
			return "", "", ""
		}
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return value, nil, fmt.Sprintf("Bitte ein Datum im Format JJJJ-MM-TT eingeben (%s).", field.Label)
		}
		return value, value, ""
	case TypeSelect, TypeRadio:
		if value == "" {
			if field.Required {
				return "", nil, requiredMessage(field)
			}
			return "", "", ""
		}
		if len(field.Choices) > 0 && !contains(field.Choices, value) {
			return value, nil, fmt.Sprintf("Bitte eine der angebotenen Optionen wählen (%s).", field.Label)
		}
		return value, value, ""
	default: // text, textarea
		if value == "" {
			if field.Required {
				return "", nil, requiredMessage(field)
			}
			return "", "", ""
		}
		runes := len([]rune(value))
		if field.Min > 0 && runes < field.Min {
			return value, nil, fmt.Sprintf("Bitte mindestens %d Zeichen eingeben (%s).", field.Min, field.Label)
		}
		if field.Max > 0 && runes > field.Max {
			return value, nil, fmt.Sprintf("Bitte höchstens %d Zeichen eingeben (%s).", field.Max, field.Label)
		}
		if field.Max == 0 && field.Type == TypeText && runes > 500 {
			return value, nil, fmt.Sprintf("Bitte höchstens 500 Zeichen eingeben (%s).", field.Label)
		}
		if field.Max == 0 && field.Type == TypeTextarea && runes > 5000 {
			return value, nil, fmt.Sprintf("Bitte höchstens 5000 Zeichen eingeben (%s).", field.Label)
		}
		return value, value, ""
	}
}

func parseMultiField(field Field, raw []string) (string, any, string) {
	chosen := make([]string, 0, len(raw))
	for _, value := range raw {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if len(field.Choices) > 0 && !contains(field.Choices, value) {
			return "", nil, fmt.Sprintf("Bitte nur angebotene Optionen wählen (%s).", field.Label)
		}
		chosen = append(chosen, value)
	}
	if len(chosen) == 0 {
		if field.Required {
			return "", nil, requiredMessage(field)
		}
		return "", "", ""
	}
	if field.Min > 0 && len(chosen) < field.Min {
		return "", nil, fmt.Sprintf("Bitte mindestens %d Optionen wählen (%s).", field.Min, field.Label)
	}
	if field.Max > 0 && len(chosen) > field.Max {
		return "", nil, fmt.Sprintf("Bitte höchstens %d Optionen wählen (%s).", field.Max, field.Label)
	}
	sort.Strings(chosen)
	return strings.Join(chosen, ", "), toAnySlice(chosen), ""
}

// parseNumber accepts integers and decimals (dot notation).
func parseNumber(value string) (float64, bool) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func isTruthy(value string) bool {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "1", "on", "true", "yes", "ja":
		return true
	}
	return false
}

func requiredMessage(field Field) string {
	return fmt.Sprintf("Bitte dieses Feld ausfüllen (%s).", field.Label)
}

func contains(choices []string, value string) bool {
	for _, choice := range choices {
		if choice == value {
			return true
		}
	}
	return false
}

func toAnySlice(values []string) []any {
	result := make([]any, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

// Bind turns stored object data into display values for a form
// (editor-style prefill before an update).
func Bind(spec Spec, data map[string]any) map[string]string {
	values := map[string]string{}
	for _, field := range spec.Fields {
		stored, ok := data[field.Name]
		if !ok {
			continue
		}
		switch typed := stored.(type) {
		case string:
			values[field.Name] = typed
		case bool:
			if typed {
				values[field.Name] = "1"
			}
		case []any:
			chosen := make([]string, 0, len(typed))
			for _, item := range typed {
				chosen = append(chosen, fmt.Sprint(item))
			}
			values[field.Name] = strings.Join(chosen, ", ")
		default:
			values[field.Name] = fmt.Sprint(typed)
		}
	}
	return values
}

// Save files a parsed result as an object: optional folder by path
// (created when missing), a unique key and, when the spec says so, a
// publish right away. The controller stays free to do this manually.
func Save(ctx context.Context, objects site.FormObjects, spec Spec, result Result) (site.CreatedObject, error) {
	if !result.OK {
		return site.CreatedObject{}, fmt.Errorf("save refused: the form has field errors")
	}
	var parentID *int64
	if spec.FolderPath != "" {
		folder, err := objects.EnsureFolder(ctx, spec.FolderPath)
		if err != nil {
			return site.CreatedObject{}, fmt.Errorf("ensure folder %s: %w", spec.FolderPath, err)
		}
		parentID = &folder
	}
	base := spec.KeyBase
	if base == "" {
		base = spec.ClassKey
	}
	key, err := objects.UniqueKey(ctx, parentID, base)
	if err != nil {
		return site.CreatedObject{}, fmt.Errorf("unique key: %w", err)
	}
	created, err := objects.Create(ctx, site.NewObject{
		ParentID:  parentID,
		Key:       key,
		ClassKey:  spec.ClassKey,
		Data:      result.Data,
		Published: spec.Published,
	})
	if err != nil {
		return site.CreatedObject{}, fmt.Errorf("create %s object: %w", spec.ClassKey, err)
	}
	return created, nil
}

// Update writes parsed data into an existing object (still to be
// published separately for live content).
func Update(ctx context.Context, objects site.FormObjects, id int64, result Result) error {
	if !result.OK {
		return fmt.Errorf("update refused: the form has field errors")
	}
	if err := objects.Update(ctx, id, result.Data); err != nil {
		return fmt.Errorf("update object %d: %w", id, err)
	}
	return nil
}

// ActionFunc is one controller action behind a submit button.
type ActionFunc func(context.Context, site.DocumentFormRequest) (site.FormResult, error)

// Actions dispatches a protected form post onto one of several
// handlers: the action field (default "action") selects the button;
// empty or unknown actions fall back to Submit. This is how a single
// template serves create, update and delete buttons.
type Actions struct {
	Field   string
	Submit  ActionFunc
	Named   map[string]ActionFunc
	Default ActionFunc // used when Submit is unset
}

// Dispatch runs the selected handler.
func (a Actions) Dispatch(ctx context.Context, request site.DocumentFormRequest) (site.FormResult, error) {
	field := a.Field
	if field == "" {
		field = "action"
	}
	name := strings.TrimSpace(request.Values.Get(field))
	if name == "" {
		if a.Submit != nil {
			return a.Submit(ctx, request)
		}
		if a.Default != nil {
			return a.Default(ctx, request)
		}
		return site.FormResult{}, fmt.Errorf("no default form action")
	}
	handler, ok := a.Named[name]
	if !ok {
		if a.Default != nil {
			return a.Default(ctx, request)
		}
		if a.Submit != nil {
			return a.Submit(ctx, request)
		}
		return site.FormResult{}, fmt.Errorf("unknown form action %q", name)
	}
	return handler(ctx, request)
}

// ParseRequest is a convenience wrapper around Parse for form requests.
func ParseRequest(spec Spec, request site.DocumentFormRequest) Result {
	return Parse(spec, request.Values)
}
