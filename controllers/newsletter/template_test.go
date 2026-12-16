package newsletter

import (
	"bytes"
	"html/template"
	"os"
	"strings"
	"testing"
)

type newsletterTemplateDoc struct{}

func (newsletterTemplateDoc) Editable() newsletterTemplateEditables {
	return newsletterTemplateEditables{}
}

type newsletterTemplateEditables struct{}

func (newsletterTemplateEditables) Input(string, ...map[string]any) string   { return "Title" }
func (newsletterTemplateEditables) Wysiwyg(string, ...map[string]any) string { return "Content" }

func TestNewsletterTemplateUnsubscribeLink(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/emails/newsletter.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("newsletter").Funcs(template.FuncMap{
		"dict": func(...any) map[string]any { return map[string]any{} },
	}).Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		data map[string]any
		want bool
	}{
		{"preview", map[string]any{}, false},
		{"ordinary email", nil, false},
		{"newsletter", map[string]any{"UnsubscribeURL": "https://example.test/unsubscribe?token=synthetic"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			err := view.Execute(&output, map[string]any{"Data": tt.data, "Doc": newsletterTemplateDoc{}, "SiteName": "Example", "Subject": "News"})
			if err != nil || strings.Contains(output.String(), "Newsletter abbestellen") != tt.want {
				t.Fatalf("unsubscribe link: want=%v error=%v", tt.want, err)
			}
		})
	}
}
