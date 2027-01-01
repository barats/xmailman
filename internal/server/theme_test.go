package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/barats/xmailman/internal/config"
	xmail "github.com/barats/xmailman/internal/mail"
	"github.com/barats/xmailman/internal/store/sqlite"
)

func themeServer(t *testing.T, customCSS, assetsDir string) *httptest.Server {
	t.Helper()
	web := fstest.MapFS{
		"web/build/index.html": {Data: []byte(testShell)},
	}
	st, err := sqlite.OpenInMemory()
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	cfg := &config.Config{Web: config.WebConfig{
		BaseURL:         "http://test.local",
		SiteName:        "Test Lists",
		CustomCSS:       customCSS,
		CustomAssetsDir: assetsDir,
	}}
	pipeline := &xmail.Pipeline{Store: st, WebBaseURL: cfg.Web.BaseURL}
	srv := New(cfg, st, slog.New(slog.NewTextHandler(io.Discard, nil)), pipeline, "test", web)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestCustomThemeServingAndInjection(t *testing.T) {
	dir := t.TempDir()
	cssPath := filepath.Join(dir, "custom.css")
	if err := os.WriteFile(cssPath, []byte("body { background: silver; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(filepath.Join(assetsDir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "logo.txt"), []byte("logo-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "sub", "file.txt"), []byte("sub-data"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := themeServer(t, cssPath, assetsDir)

	// The SPA shell links the custom stylesheet after the embedded one.
	body := getBody(t, ts, "/")
	embeddedAt := strings.Index(body, `href="/_app/a.css"`)
	customAt := strings.Index(body, `rel="stylesheet" href="/custom.css"`)
	if embeddedAt < 0 || customAt < 0 || customAt < embeddedAt {
		t.Errorf("custom stylesheet link missing or before embedded CSS:\n%s", body)
	}

	resp, err := ts.Client().Get(ts.URL + "/custom.css")
	if err != nil {
		t.Fatal(err)
	}
	cssBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(cssBody) != "body { background: silver; }\n" {
		t.Errorf("GET /custom.css = %d %q", resp.StatusCode, cssBody)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/css; charset=utf-8" {
		t.Errorf("custom.css Content-Type = %q", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("custom.css Cache-Control = %q", got)
	}

	// Edits are served without restarting.
	if err := os.WriteFile(cssPath, []byte("body { color: red; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if body := getBody(t, ts, "/custom.css"); body != "body { color: red; }\n" {
		t.Errorf("updated custom.css = %q", body)
	}

	// Custom assets are served under /custom/.
	resp, err = ts.Client().Get(ts.URL + "/custom/logo.txt")
	if err != nil {
		t.Fatal(err)
	}
	assetBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(assetBody) != "logo-data" {
		t.Errorf("GET /custom/logo.txt = %d %q", resp.StatusCode, assetBody)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("asset Cache-Control = %q", got)
	}

	// Directory paths are never listed.
	for _, path := range []string{"/custom/", "/custom/sub/"} {
		resp, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}

	// Only GET/HEAD are allowed.
	for _, path := range []string{"/custom.css", "/custom/logo.txt"} {
		resp, err := ts.Client().Post(ts.URL+path, "text/plain", strings.NewReader("x"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, resp.StatusCode)
		}
	}
}

func TestCustomThemeDisabled(t *testing.T) {
	ts := themeServer(t, "", "")
	if body := getBody(t, ts, "/"); strings.Contains(body, "/custom.css") {
		t.Errorf("disabled custom css should not be linked:\n%s", body)
	}
	for _, path := range []string{"/custom.css", "/custom/logo.txt"} {
		resp, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestCustomThemeMissingFileAfterStartup(t *testing.T) {
	dir := t.TempDir()
	cssPath := filepath.Join(dir, "custom.css")
	if err := os.WriteFile(cssPath, []byte("a{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := themeServer(t, cssPath, "")
	if err := os.Remove(cssPath); err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Get(ts.URL + "/custom.css")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing custom css status = %d, want 404", resp.StatusCode)
	}
}
