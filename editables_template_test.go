package skeleton_test

// Editables example test: the skeleton starts the real tonkago
// server with its own theme (no bricks needed), creates a page with
// the editables-test template through the studio API, publishes it
// and asserts the placed editables on the public page and in the
// editmode preview.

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

// exampleEditables is the stored-editable payload for the example
// page: the flat core editables the template places.
func exampleEditables() []map[string]any {
	return []map[string]any{
		{"name": "demo_title", "type": "input", "data": map[string]any{"text": "Editables-Test"}},
		{"name": "demo_textarea", "type": "textarea", "data": map[string]any{"text": "Freitext aus dem Textarea-Editable."}},
		{"name": "demo_wysiwyg", "type": "wysiwyg", "data": map[string]any{"text": "<p>Gestylter <b>Text</b>.</p>"}},
		{"name": "demo_select", "type": "select", "data": map[string]any{"text": "zwei"}},
		{"name": "demo_image", "type": "image", "data": map[string]any{"asset_id": "7", "alt": "Rösttrommel", "title": "Rösttrommel"}},
		{"name": "demo_link", "type": "link", "data": map[string]any{"target": "https://example.com", "label": "Beispiel-Link"}},
	}
}

func TestEditablesTemplateEndToEnd(t *testing.T) {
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
	// the skeleton's own templates folder. No bricks are mounted:
	// the example page must work on a first installation without the
	// separate bricks repository.
	bricksDir := filepath.Join(t.TempDir(), "bricks")
	if err := os.MkdirAll(bricksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TONKAGO_THEMES_DIR", "./templates")
	t.Setenv("TONKAGO_BRICKS_DIR", bricksDir)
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

	// --- create + configure + publish the example page ---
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

	// A reused test database may still hold an example page from a
	// previous run — purge it.
	code, body := requestJSON(http.MethodGet, "/admin/api/v1/documents", "")
	var existing []struct {
		ID   int64  `json:"id"`
		Key  string `json:"key"`
		Type string `json:"type"`
	}
	if code == http.StatusOK {
		_ = json.Unmarshal(body, &existing)
		for _, document := range existing {
			if document.Key == "editables-test" && document.Type == "document" {
				_, _ = requestJSON(http.MethodDelete,
					fmt.Sprintf("/admin/api/v1/documents/%d?force=true", document.ID), "")
			}
		}
	}

	code, body = requestJSON(http.MethodPost, "/admin/api/v1/documents",
		`{"site_id":1,"key":"editables-test","type":"document","template":"site/documents/editables-test.html","language":"de"}`)
	if code != http.StatusCreated {
		t.Fatalf("create example page = %d (%s)", code, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(body, &created)

	// The theme lists the example template for the studio.
	code, body = requestJSON(http.MethodGet, "/admin/api/v1/document-templates", "")
	if code != http.StatusOK || !strings.Contains(string(body), "site/documents/editables-test.html") {
		t.Fatalf("editables template not listed = %d (%s)", code, body)
	}

	// Settings + editables as working draft, then publish.
	code, body = requestJSON(http.MethodPut,
		fmt.Sprintf("/admin/api/v1/documents/%d/settings", created.ID),
		`{"template":"site/documents/editables-test.html","seo_title":"Editables-Test","nav_name":"Editables-Test"}`)
	if code != http.StatusOK {
		t.Fatalf("settings = %d (%s)", code, body)
	}
	editablesPayload, _ := json.Marshal(map[string]any{"editables": exampleEditables()})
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

	// --- public page: the placed editables render ---
	publicClient := &http.Client{}
	publicResponse, err := publicClient.Get(base + "/editables-test")
	if err != nil {
		t.Fatalf("public example: %v", err)
	}
	defer func() { _ = publicResponse.Body.Close() }()
	publicHTML, _ := io.ReadAll(publicResponse.Body)
	html := string(publicHTML)
	if publicResponse.StatusCode != http.StatusOK {
		t.Fatalf("public example = %d (%s)", publicResponse.StatusCode, html)
	}
	for _, want := range []string{
		"Editables-Test",
		"Freitext aus dem Textarea-Editable.",
		"Gestylter <b>Text</b>",
		`href="https://example.com"`,
		"Beispiel-Link",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("public example missing %q in %q", want, html)
		}
	}
	if strings.Contains(html, "data-tonkago-editable") {
		t.Fatalf("editmode markers in public page: %q", html)
	}

	// --- editmode preview: markers for the placed editables + area ---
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
		`data-tonkago-editable="demo_title"`,
		`data-tonkago-editable="demo_textarea"`,
		`data-tonkago-editable="demo_wysiwyg"`,
		`data-tonkago-editable="demo_select"`,
		`data-tonkago-editable="demo_image"`,
		`data-tonkago-editable="demo_link"`,
		`data-area="testmain"`,
		`<option value="zwei" selected>`,
	} {
		if !strings.Contains(preview, want) {
			t.Fatalf("preview marker missing %q in %q", want, preview)
		}
	}
}
