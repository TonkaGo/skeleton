package demo

import (
	"context"
	"fmt"

	"github.com/tonkago/tonkago/site"
)

func controllerDemo(ctx context.Context, request site.DocumentRequest) (map[string]any, error) {
	if request.Objects == nil {
		return nil, fmt.Errorf("object reader unavailable")
	}
	articles, err := request.Objects.List(ctx, site.ObjectFilter{
		ClassKey: "demo_article",
		Order:    "key asc",
		Page:     1,
		PerPage:  10,
	})
	if err != nil {
		return nil, fmt.Errorf("load demo articles: %w", err)
	}
	return map[string]any{"Articles": articles}, nil
}

func homeController(ctx context.Context, request site.DocumentRequest) (map[string]any, error) {
	return controllerDemo(ctx, request)
}

func editablesController(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
	return map[string]any{"Value": "editables"}, nil
}

func testAController(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
	return map[string]any{"Value": "aus Test-Controller A"}, nil
}

func testBController(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
	return map[string]any{"Value": "aus Test-Controller B"}, nil
}

// Registrations returns this area's controller registrations for the
// project binary (see controllers/README.md). The test-b key shows
// the document-level controller selection: a page with template
// test-a and controller key "test-b" renders the fixed test-b view.
func Registrations() []site.Registration {
	return []site.Registration{
		{Template: "site/documents/controller-demo.html", Controller: controllerDemo},
		{Template: "site/documents/test-a.html", Controller: testAController},
		{Template: "site/documents/test-a.html", Key: "test-b", Controller: testBController, View: "site/documents/test-b.html"},
		{Key: "default.home", Template: "site/documents/home.html", View: "site/documents/home.html", Controller: homeController},
		{Key: "default.editables", Template: "site/documents/editables-test.html", View: "site/documents/editables-test.html", Controller: editablesController},
	}
}
