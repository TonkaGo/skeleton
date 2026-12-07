package main

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"os"
	"strings"
	"testing"

	"github.com/tonkago/tonkago/site"
)

type demoObjects struct {
	filter site.ObjectFilter
	err    error
}

func (objects *demoObjects) List(_ context.Context, filter site.ObjectFilter) (site.ObjectPage, error) {
	objects.filter = filter
	return site.ObjectPage{Items: []site.Object{{Key: "example"}}}, objects.err
}

func (*demoObjects) ByID(context.Context, int64) (*site.Object, error)    { return nil, nil }
func (*demoObjects) ByPath(context.Context, string) (*site.Object, error) { return nil, nil }

func TestControllerDemo(t *testing.T) {
	objects := &demoObjects{}
	data, err := controllerDemo(context.Background(), site.PageRequest{Objects: objects, Preview: true})
	if err != nil {
		t.Fatal(err)
	}

	articles, ok := data["Articles"].(site.ObjectPage)
	if !ok || len(articles.Items) != 1 || articles.Items[0].Key != "example" {
		t.Fatalf("articles = %#v", data["Articles"])
	}
	if objects.filter.ClassKey != "demo_article" || objects.filter.PerPage != 10 {
		t.Fatalf("filter = %#v", objects.filter)
	}
	expected := errors.New("database failure")
	objects.err = expected
	if _, err := controllerDemo(context.Background(), site.PageRequest{Objects: objects}); !errors.Is(err, expected) {
		t.Fatalf("controller error = %v", err)
	}
}

type demoDocument struct{}

func (demoDocument) Input(string, map[string]any) string   { return "Titel" }
func (demoDocument) Wysiwyg(string, map[string]any) string { return "Einleitung" }

func TestControllerDemoTemplate(t *testing.T) {
	source, err := os.ReadFile("../../templates/site/pages/controller-demo.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("page").Funcs(template.FuncMap{
		"dict": func(values ...any) map[string]any {
			return map[string]any{values[0].(string): values[1]}
		},
	}).Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name       string
		controller any
		want       string
	}{
		{name: "object data is escaped", controller: map[string]any{"Articles": site.ObjectPage{Items: []site.Object{{Key: "<script>"}}}}, want: "&lt;script&gt;"},
		{name: "empty class", controller: map[string]any{"Articles": site.ObjectPage{}}, want: "Keine veröffentlichten Objekte"},
		{name: "controller not registered", want: "Beispiel-Controller ist in diesem Server nicht registriert"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := view.ExecuteTemplate(&output, "content", map[string]any{"Doc": demoDocument{}, "Controller": tt.controller}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), tt.want) {
				t.Fatalf("output = %q, want %q", output.String(), tt.want)
			}
		})
	}
}
