// Package defaults mirrors the reference project's DefaultController:
// one fixed-view action per key, selected per page in its settings
// (or by the page's template registration). Each action renders its
// own fixed view, like returning a template response per action.
package defaults

import (
	"context"

	"github.com/tonkago/tonkago/site"
)

func renderOnly(values map[string]any) site.DocumentController {
	return func(_ context.Context, _ site.DocumentRequest) (map[string]any, error) {
		return values, nil
	}
}

// Registrations returns the default actions with their fixed views.
func Registrations() []site.Registration {
	return []site.Registration{
		{Key: "default.home", Template: "site/documents/home.html", View: "site/documents/home.html", Controller: renderOnly(nil)},
		{Key: "default.default", Template: "site/documents/default.html", View: "site/documents/default.html", Controller: renderOnly(nil)},
		{Key: "default.video", Template: "site/documents/video.html", View: "site/documents/video.html", Controller: renderOnly(nil)},
		{Key: "default.gallery", Template: "site/documents/gallery.html", View: "site/documents/gallery.html", Controller: renderOnly(nil)},
		{Key: "default.linktree", Template: "site/documents/linktree.html", View: "site/documents/linktree.html", Controller: renderOnly(nil)},
		{Key: "default.editables", Template: "site/documents/editables-test.html", View: "site/documents/editables-test.html", Controller: renderOnly(nil)},
	}
}
