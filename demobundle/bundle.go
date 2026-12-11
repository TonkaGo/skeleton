// Package demobundle is the end-to-end extensibility proof
// (ARCHITECTURE.md §Erweiterbarkeit): it uses only the public TonkaGo
// API — no core changes — and delivers every extension point in one
// bundle:
//
//  1. an admin area with its own navigation group and permission,
//  2. a custom object field type (demo_color) with a select widget,
//  3. a custom editable type (demo_quote) for disk setup + .Doc.Editable.Custom,
//  4. a Before-publish veto for a guarded object class,
//  5. a background worker,
//  6. a public route under /b/demo/.
package demobundle

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/tonkago/tonkago"
	"github.com/tonkago/tonkago/bundle"
)

// Key is the bundle key (plugin routes and public routes).
const Key = "demo"

// Permission guards the plugin area.
const Permission = "demo.manage"

// GuardedClass is the object class the veto hook protects: publishing
// requires the field "approved" to be true.
const GuardedClass = "DemoGuarded"

// Bundle returns the compiled demo bundle for tonkago.WithBundle.
func Bundle() tonkago.Bundle {
	return &demoBundle{}
}

type demoBundle struct {
	host bundle.Host
}

func (b *demoBundle) Manifest() tonkago.BundleManifest {
	return tonkago.BundleManifest{
		Key:         Key,
		Name:        "Demo-Bundle",
		Version:     "1.0.0",
		Description: "End-to-End-Nachweis der Erweiterungspunkte (nur Skeleton, kein Core-Change).",
		Permissions: []string{Permission},
		Navigation: []tonkago.BundleNavigationItem{
			{
				Key:    "demo",
				Label:  "Demo-Bundle",
				Icon:   "extension",
				Parent: "extensions",
				Route:  "/index",
			},
		},
		Routes: []tonkago.BundleRoute{
			{Method: "GET", Path: "/index"},
		},
		StudioModule: "/studio-module.js",
		// The demo-quote brick ships inside this bundle (bricks.go);
		// a project bricks/demo-quote folder overrides it.
		BrickKeys: []string{"demo-quote"},
	}
}

// AdminHandler serves the plugin pages under /admin/plugins/demo.
// The host mounts the handler at the bundle prefix but passes the full
// request path (chi Mount behavior), so routes match full paths.
func (b *demoBundle) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/plugins/demo/index", b.adminIndex)
	mux.HandleFunc("GET /admin/plugins/demo/studio-module.js", b.studioModule)
	return mux
}

// studioModule serves the native studio module of the bundle (ES
// module, no build step; the studio imports it at startup).
func (b *demoBundle) studioModule(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = io.WriteString(w, studioModuleJS)
}

// studioModuleJS registers a native tab, a navigation entry, a tree
// context-menu item and a demo_color widget through the studio SDK
// (ARCHITECTURE.md §Erweiterbarkeit, D4).
const studioModuleJS = `// TonkaGo studio module of the demo bundle (plain ES module).
export function init(sdk) {
  sdk.registerTab({
    kind: "demo-native",
    title: "Demo (native)",
    render(sdk) {
      const { h } = sdk;
      return h("div", { className: "demo-native-tab" },
        h("h2", null, "Demo-Bundle (native UI)"),
        h("p", null, "Dieses Tab kommt aus dem Demo-Bundle — ohne Iframe."),
        h("button", { type: "button", onClick: () => sdk.toast("Hallo aus dem nativen Modul", "success") }, "Toast zeigen")
      );
    },
  });
  sdk.registerNav({ key: "demo-native", label: "Demo (native)", icon: "extension", module: "demo-native", parent: "extensions" });
  sdk.registerContextMenu({
    kind: "object",
    label: "Demo-Info (Bundle)",
    action(node) {
      sdk.toast("Objekt " + node.key + " (" + node.path + ")", "info");
    },
  });
  sdk.registerFieldWidget("demo_color", function (field, value, onChange) {
    const options = [""].concat(field.options || []);
    return sdk.h("select", { value: value, onChange: function (event) { onChange(event.target.value); } },
      options.map(function (option) { return sdk.h("option", { key: option, value: option }, option || "–"); }));
  });
}
`

var adminPage = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="de"><head><meta charset="utf-8"><title>Demo-Bundle</title></head>
<body>
<h1>Demo-Bundle</h1>
<p>Verwalteter Bereich des Demo-Bundles; Rechte: {{ .Permission }}.</p>
<p>Gesicherte Objektklasse: {{ .GuardedClass }} (Publish-Veto ohne approved=true).</p>
</body></html>`))

func (b *demoBundle) adminIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = adminPage.Execute(w, map[string]any{
		"Permission":   Permission,
		"GuardedClass": GuardedClass,
	})
}

// FieldTypes registers the demo field type through the public API.
func (b *demoBundle) FieldTypes() []tonkago.FieldTypeSpec {
	return []tonkago.FieldTypeSpec{{
		Name:            "demo_color",
		Label:           "Farbe (Demo)",
		Group:           "Demo",
		EditorKind:      tonkago.EditorKindSelect,
		RequiresOptions: true,
		Validate:        validateColor,
	}}
}

// validateColor accepts one of the declared options.
func validateColor(field tonkago.FieldSpec, value any) (any, string) {
	text, ok := value.(string)
	if !ok {
		return nil, "type"
	}
	text = strings.TrimSpace(text)
	for _, option := range field.Options {
		if option == text {
			return text, ""
		}
	}
	return nil, "option"
}

// Hooks vetoes publishing of the guarded class without approval.
func (b *demoBundle) Hooks() []tonkago.HookRegistration {
	return []tonkago.HookRegistration{{
		Name: "demo-guarded-publish",
		Hook: func(ctx context.Context, event tonkago.HookEvent) error {
			if event.Kind != tonkago.HookKindObject || event.Action != tonkago.HookActionPublish {
				return nil
			}
			if b.host == nil {
				return nil
			}
			access := bundle.Access{IsAdmin: true}
			object, err := b.host.GetObject(ctx, access, event.ID)
			if err != nil || object == nil {
				return nil // missing target: the mutation fails anyway
			}
			if object.ClassKey != strings.ToLower(GuardedClass) {
				return nil
			}
			approved, _ := object.Data["approved"].(bool)
			if !approved {
				return &tonkago.HookVetoError{Message: fmt.Sprintf("Objekt %s ist nicht genehmigt (approved fehlt oder ist falsch)", object.Key)}
			}
			return nil
		},
	}}
}

// BindHost receives the public host before any handler runs.
func (b *demoBundle) BindHost(host bundle.Host) {
	b.host = host
}

// Workers runs a heartbeat worker (log only; proof of the lifecycle).
func (b *demoBundle) Workers() []bundle.Worker {
	return []bundle.Worker{&heartbeat{}}
}

type heartbeat struct {
	cancel context.CancelFunc
}

func (h *heartbeat) Start(ctx context.Context) {
	ctx, h.cancel = context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				slog.DebugContext(ctx, "demo bundle heartbeat")
			}
		}
	}()
}

func (h *heartbeat) Stop(ctx context.Context) error {
	if h.cancel != nil {
		h.cancel()
	}
	return nil
}

// PublicRoutes exposes /b/demo/ping (unauthenticated by design).
func (b *demoBundle) PublicRoutes() []bundle.PublicRoute {
	return []bundle.PublicRoute{{
		Method: "GET",
		Path:   "/ping",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"bundle":"demo","status":"ok"}`))
		}),
	}}
}
