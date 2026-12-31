package skeleton_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tonkago "github.com/TonkaGo/TonkaGoCore"
)

func TestStarterEndToEnd(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set (scripts/test-db.sh)")
	}

	t.Setenv("TONKAGO_DATABASE_URL", databaseURL)
	t.Setenv("TONKAGO_BIND_ADDR", "127.0.0.1:8077")
	t.Setenv("TONKAGO_DATA_DIR", t.TempDir())
	// The test process runs in the skeleton package dir; the theme is
	// the private theme build. No bricks are mounted:
	// the example page must work on a first installation without the
	// separate bricks repository.
	bricksDir := filepath.Join(t.TempDir(), "bricks")
	if err := os.MkdirAll(bricksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("var/build/themes/site/emails/contact.inky.html"); err != nil {
		t.Fatal("build the private theme tree first with bun run build:email in frontend/")
	}
	t.Setenv("TONKAGO_THEMES_DIR", "./var/build/themes")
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
	t.Setenv("TONKAGO_USER_PASSWORD", "Demo-Passwort-42!")
	cli.Reset()
	if err := tonkago.Run([]string{"user", "create", "admin", "admin@example.com", "Admin", "--admin"}, &cli); err != nil {
		if !strings.Contains(err.Error(), "conflict") {
			t.Fatalf("create admin: %v (%s)", err, cli.String())
		}
	}

	// Serve in the background; the graceful shutdown stops with the test.
	serverError := make(chan error, 1)
	go func() { serverError <- tonkago.Run([]string{"serve"}, io.Discard) }()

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
		payload, _ := json.Marshal(map[string]any{"username": "admin", "password": "Demo-Passwort-42!"})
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

	key := fmt.Sprintf("starter-test-%d", time.Now().UnixNano())
	code, body := requestJSON(http.MethodPost, "/admin/api/v1/documents",
		fmt.Sprintf(`{"site_id":1,"parent_id":1,"key":"%s","type":"document","template":"site/documents/default.html","language":"de"}`, key))
	if code != http.StatusCreated {
		t.Fatalf("create example page = %d (%s)", code, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(body, &created)

	// The theme lists the example template for the studio.
	code, body = requestJSON(http.MethodGet, "/admin/api/v1/document-templates", "")
	if code != http.StatusOK || !strings.Contains(string(body), "site/documents/default.html") {
		t.Fatalf("editables template not listed = %d (%s)", code, body)
	}

	// Check the generated templates through the same API that Studio uses.
	code, body = requestJSON(http.MethodGet, "/admin/api/v1/email-templates", "")
	for _, name := range []string{"contact", "dispatch"} {
		if code != http.StatusOK || !strings.Contains(string(body), "site/emails/"+name+".inky.html") {
			t.Fatalf("missing email template %s (status %d)", name, code)
		}
	}
	code, body = requestJSON(http.MethodPost, "/admin/api/v1/documents",
		fmt.Sprintf(`{"site_id":1,"parent_id":1,"key":"%s-mail","type":"email","template":"site/emails/contact.inky.html"}`, key))
	var mail struct {
		ID int64 `json:"id"`
	}
	if code != http.StatusCreated || json.Unmarshal(body, &mail) != nil || mail.ID == 0 {
		t.Fatalf("create email = %d (%s)", code, body)
	}
	mailPath := fmt.Sprintf("/admin/api/v1/documents/%d", mail.ID)
	code, body = requestJSON(http.MethodPost, mailPath+"/save",
		`{"editables":[{"name":"headline","type":"input","data":{"text":"Email preview test"}}]}`)
	if code != http.StatusOK {
		t.Fatalf("save email = %d (%s)", code, body)
	}
	code, body = requestJSON(http.MethodGet, mailPath+"/preview", "")
	if code != http.StatusOK {
		t.Fatalf("preview email = %d", code)
	}
	for _, want := range []string{"Email preview test", "white-space:pre-line", "@media", "<table"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("contact preview missing %q", want)
		}
	}

	// Settings + editables as working draft, then publish.
	code, body = requestJSON(http.MethodPut,
		fmt.Sprintf("/admin/api/v1/documents/%d/settings", created.ID),
		`{"template":"site/documents/default.html","seo_title":"Starter test","nav_name":"Starter test"}`)
	if code != http.StatusOK {
		t.Fatalf("settings = %d (%s)", code, body)
	}
	editablesPayload, _ := json.Marshal(map[string]any{"editables": []map[string]any{{"name": "headline", "type": "input", "data": map[string]any{"text": "Starter headline"}}}})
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
	publicResponse, err := publicClient.Get(base + "/" + key)
	if err != nil {
		t.Fatalf("public example: %v", err)
	}
	defer func() { _ = publicResponse.Body.Close() }()
	publicHTML, _ := io.ReadAll(publicResponse.Body)
	html := string(publicHTML)
	if publicResponse.StatusCode != http.StatusOK {
		t.Fatalf("public example = %d (%s)", publicResponse.StatusCode, html)
	}
	for _, want := range []string{"Starter headline"} {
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
	for _, want := range []string{`data-tonkago-editable="headline"`, `data-area="content"`} {
		if !strings.Contains(preview, want) {
			t.Fatalf("preview marker missing %q in %q", want, preview)
		}
	}
}
