package skeleton_test

// Demo-Template test (Tonka-Rösterei theme): the skeleton starts the
// real tonkago server with its own theme and the core bricks, creates
// the demo page through the studio API, publishes it and asserts every
// editable on the public page and in the editmode preview.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tonkago "github.com/tonkago/tonkago"
)

// demoEditables is the stored-editable payload the studio sends for the
// demo page: every base editable plus all five bricks in two areas.
func demoEditables() []map[string]any {
	return []map[string]any{
		{"name": "kicker", "type": "input", "data": map[string]any{"text": "Handgeröstet seit 1998"}},
		{"name": "headline", "type": "input", "data": map[string]any{"text": "Die Tonka-Rösterei"}},
		{"name": "intro", "type": "textarea", "data": map[string]any{"text": "Kleine Chargen, große Aromen — direkt aus der Rösttrommel."}},
		{"name": "cta_link", "type": "link", "data": map[string]any{"target": "https://example.com/shop", "label": "Zum Shop"}},
		{"name": "hero_image", "type": "image", "data": map[string]any{"asset_id": "7", "alt": "Rösttrommel", "title": "Rösttrommel"}},
		{"name": "story", "type": "wysiwyg", "data": map[string]any{"text": "<p>Wir rösten <b>langsam</b> bei niedriger Hitze.</p>"}},
		{"name": "sidebar_note", "type": "textarea", "data": map[string]any{"text": "Abholung donnerstags."}},
		{"name": "card_style", "type": "select", "data": map[string]any{"text": "dark"}},
		{"name": "areas:main", "type": "block", "data": map[string]any{
			"bricks": []any{
				map[string]any{"id": "b1", "type": "headline", "data": map[string]any{"text": "Sorten des Monats"}},
				map[string]any{"id": "b2", "type": "richtext", "data": map[string]any{"text": "<p>Tonka-Bohne trifft <i>Ethiopien</i>.</p>"}},
				map[string]any{"id": "b3", "type": "image", "data": map[string]any{"asset_id": "7", "caption": "Frische Bohne"}},
				map[string]any{"id": "b4", "type": "gallery", "data": map[string]any{"asset_ids": []any{"7", "8"}}},
				map[string]any{"id": "b5", "type": "link", "data": map[string]any{"target": "https://example.com/news", "label": "Newsletter"}},
			},
		}},
		{"name": "areas:sidebar", "type": "block", "data": map[string]any{
			"bricks": []any{
				map[string]any{"id": "s1", "type": "headline", "data": map[string]any{"text": "Öffnungszeiten"}},
			},
		}},
	}
}

func TestDemoTemplateEndToEnd(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set (scripts/test-db.sh)")
	}

	repoRoot, err := filepath.Abs("../tonkago")
	if err != nil {
		t.Fatalf("resolve core repo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "go.mod")); err != nil {
		t.Skipf("core checkout not available next to the skeleton: %v", err)
	}

	t.Setenv("TONKAGO_DATABASE_URL", databaseURL)
	t.Setenv("TONKAGO_BIND_ADDR", "127.0.0.1:8077")
	t.Setenv("TONKAGO_DATA_DIR", t.TempDir())
	// The test process runs in the skeleton package dir; the theme is
	// the skeleton's own templates folder, the bricks come from the
	// core checkout (local replace).
	t.Setenv("TONKAGO_THEMES_DIR", "./templates")
	t.Setenv("TONKAGO_BRICKS_DIR", filepath.Join(repoRoot, "bricks"))
	t.Setenv("TONKAGO_ADMIN_DIST_DIR", "")
	t.Setenv("TONKAGO_COOKIE_SECURE", "false")
	t.Setenv("TONKAGO_SESSION_SECRET", strings.Repeat("s", 64))

	// Migrations plus the admin user (CLI paths of the core); a reused
	// test database may already have the admin — that is fine.
	var cli bytes.Buffer
	if err := tonkago.Run([]string{"migrate"}, &cli); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Setenv("TONKAGO_USER_PASSWORD", "demo-password")
	cli.Reset()
	if err := tonkago.Run([]string{"user", "create", "admin", "admin@example.com", "Admin", "--admin"}, &cli); err != nil {
		if !strings.Contains(err.Error(), "conflict") {
			t.Fatalf("create admin: %v (%s)", err, cli.String())
		}
	}

	// Serve in the background; the graceful shutdown stops with the test.
	serverError := make(chan error, 1)
	go func() { serverError <- tonkago.Run([]string{"serve"}, io.Discard) }()
	t.Cleanup(func() { _ = exec.Command("true").Run() })

	base := "http://127.0.0.1:8077"
	deadline := time.Now().Add(30 * time.Second)
	for {
		response, err := http.Get(base + "/healthz")
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not become ready")
		}
		time.Sleep(200 * time.Millisecond)
	}

	// --- login ---
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	login := func() string {
		payload, _ := json.Marshal(map[string]any{"username": "admin", "password": "demo-password"})
		response, err := client.Post(base+"/admin/api/v1/auth/login", "application/json", bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		defer func() { _ = response.Body.Close() }()
		body, _ := io.ReadAll(response.Body)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("login = %d (%s)", response.StatusCode, body)
		}
		var session struct {
			CSRFToken string `json:"csrf_token"`
		}
		_ = json.Unmarshal(body, &session)
		return session.CSRFToken
	}
	csrf := login()

	// --- create + configure + publish the demo page ---
	requestJSON := func(method, target, body string) (int, []byte) {
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		request, _ := http.NewRequest(method, base+target, reader)
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		request.Header.Set("X-CSRF-Token", csrf)
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("%s %s: %v", method, target, err)
		}
		defer func() { _ = response.Body.Close() }()
		responseBody, _ := io.ReadAll(response.Body)
		return response.StatusCode, responseBody
	}

	// A reused test database may still hold a demo page from a previous
	// run — purge it (children first would be overkill here).
	code, body := requestJSON(http.MethodGet, "/admin/api/v1/documents", "")
	var existing []struct {
		ID   int64  `json:"id"`
		Key  string `json:"key"`
		Type string `json:"type"`
	}
	if code == http.StatusOK {
		_ = json.Unmarshal(body, &existing)
		for _, document := range existing {
			if document.Key == "demo" && document.Type == "document" {
				_, _ = requestJSON(http.MethodDelete,
					fmt.Sprintf("/admin/api/v1/documents/%d?force=true", document.ID), "")
			}
		}
	}

	code, body = requestJSON(http.MethodPost, "/admin/api/v1/documents",
		`{"site_id":1,"key":"demo","type":"document","template":"site/documents/demo.html","language":"de"}`)
	if code != http.StatusCreated {
		t.Fatalf("create demo page = %d (%s)", code, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(body, &created)

	// The theme lists the demo template for the studio.
	code, body = requestJSON(http.MethodGet, "/admin/api/v1/document-templates", "")
	if code != http.StatusOK || !strings.Contains(string(body), "site/documents/demo.html") {
		t.Fatalf("demo template not listed = %d (%s)", code, body)
	}

	// Settings + all editables as working draft (the template rides
	// along like the studio settings form does).
	code, body = requestJSON(http.MethodPut,
		fmt.Sprintf("/admin/api/v1/documents/%d/settings", created.ID),
		`{"template":"site/documents/demo.html","seo_title":"Demo","nav_name":"Demo"}`)
	if code != http.StatusOK {
		t.Fatalf("settings = %d (%s)", code, body)
	}
	editablesPayload, _ := json.Marshal(map[string]any{"editables": demoEditables()})
	code, body = requestJSON(http.MethodPost,
		fmt.Sprintf("/admin/api/v1/documents/%d/save", created.ID), string(editablesPayload))
	if code != http.StatusOK {
		t.Fatalf("save = %d (%s)", code, body)
	}
	code, body = requestJSON(http.MethodPost,
		fmt.Sprintf("/admin/api/v1/documents/%d/publish", created.ID), string(editablesPayload))
	if code != http.StatusOK {
		t.Fatalf("publish = %d (%s)", code, body)
	}

	// --- public page: every editable and brick renders ---
	publicClient := &http.Client{}
	publicResponse, err := publicClient.Get(base + "/demo")
	if err != nil {
		t.Fatalf("public demo: %v", err)
	}
	defer func() { _ = publicResponse.Body.Close() }()
	publicHTML, _ := io.ReadAll(publicResponse.Body)
	html := string(publicHTML)
	if publicResponse.StatusCode != http.StatusOK {
		t.Fatalf("public demo = %d (%s)", publicResponse.StatusCode, html)
	}

	for _, want := range []string{
		"Tonka-Rösterei",
		"Handgeröstet seit 1998",
		"Die Tonka-Rösterei",
		"Kleine Chargen, große Aromen",
		`href="https://example.com/shop"`,
		"Zum Shop",
		"Wir rösten <b>langsam</b>",
		"Sorten des Monats",
		"Tonka-Bohne trifft <i>Ethiopien</i>",
		"Abholung donnerstags",
		"Öffnungszeiten",
		"roast-section--dark",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("public demo missing %q in %q", want, html)
		}
	}
	// The image editable renders with alt text and the teaser thumbnail;
	// the gallery brick lists both images.
	if !strings.Contains(html, `alt="Rösttrommel"`) || !strings.Contains(html, "/thumb/teaser/7") {
		t.Fatalf("image editable missing: %q", html)
	}
	if !strings.Contains(html, "/thumb/thumb/7") || !strings.Contains(html, "/thumb/thumb/8") {
		t.Fatalf("gallery missing: %q", html)
	}
	// Public pages carry no editmode markers and no select widget.
	if strings.Contains(html, "data-tonkago-editable") || strings.Contains(html, "<select") {
		t.Fatalf("editmode artifacts in public page: %q", html)
	}

	// --- editmode preview: markers for every editable ---
	previewResponse, err := client.Get(fmt.Sprintf("%s/admin/api/v1/documents/%d/preview", base, created.ID))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	defer func() { _ = previewResponse.Body.Close() }()
	previewHTML, _ := io.ReadAll(previewResponse.Body)
	preview := string(previewHTML)
	if previewResponse.StatusCode != http.StatusOK {
		t.Fatalf("preview = %d (%s)", previewResponse.StatusCode, preview)
	}
	for _, want := range []string{
		`data-tonkago-editable="kicker"`,
		`data-tonkago-editable="headline"`,
		`data-tonkago-editable="intro"`,
		`data-tonkago-editable="cta_link"`,
		`data-tonkago-editable="hero_image"`,
		`data-tonkago-editable="story"`,
		`data-tonkago-editable="sidebar_note"`,
		`data-tonkago-editable="card_style"`,
		`data-area="main"`,
		`data-area="sidebar"`,
		`<option value="dark" selected>`,
	} {
		if !strings.Contains(preview, want) {
			t.Fatalf("preview marker missing %q in %q", want, preview)
		}
	}
}
