package webui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func bundleFS() fs.FS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte(`<!doctype html><html><body><div id="root"></div>` +
				`<script type="module" src="./assets/app-123.js"></script></body></html>`),
		},
		"assets/app-123.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}
}

func get(handler http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestSPAServesIndexForClientRoutes(t *testing.T) {
	handler := NewSPAHandler(bundleFS())

	for _, path := range []string{"/", "/users", "/gates", "/settings", "/deep/nested/route"} {
		rec := get(handler, path)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `id="root"`) {
			t.Fatalf("GET %s did not serve the app shell", path)
		}
		if cache := rec.Header().Get("Cache-Control"); cache != "no-cache" {
			t.Fatalf("GET %s Cache-Control = %q, want no-cache", path, cache)
		}
	}
}

func TestSPAServesBuiltFiles(t *testing.T) {
	handler := NewSPAHandler(bundleFS())

	rec := get(handler, "/assets/app-123.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("asset = %d, want 200", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "console.log") {
		t.Fatalf("asset body = %q", body)
	}
	if cache := rec.Header().Get("Cache-Control"); !strings.Contains(cache, "immutable") {
		t.Fatalf("asset Cache-Control = %q, want immutable", cache)
	}
}

func TestSPAMissingAssetIsNotFound(t *testing.T) {
	handler := NewSPAHandler(bundleFS())

	rec := get(handler, "/assets/missing.js")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset = %d, want 404 (an HTML answer would surface as a MIME error)", rec.Code)
	}
}

func TestSPARejectsOtherMethods(t *testing.T) {
	handler := NewSPAHandler(bundleFS())

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/users", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Fatalf("Allow = %q", allow)
	}
}

// The backend can build without a frontend; a deployed bundle is validated
// before startup and can be loaded from a separate directory.
func TestOpenExternalBundle(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err == nil {
		t.Fatal("missing index.html was accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), bundleFS().(fstest.MapFS)["index.html"].Data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("missing portal was accepted")
	}
	for _, name := range []string{"portal.html", "sw.js", "manifest.webmanifest", "icon-192.png", "icon-512.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("missing assets directory was accepted")
	}
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("empty assets directory was accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app-123.js"), []byte("console.log('app')"), 0600); err != nil {
		t.Fatal(err)
	}
	assets, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewSPAHandler(assets)
	if rec := get(handler, "/users"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `id="root"`) {
		t.Fatalf("external shell = %d %s", rec.Code, rec.Body.String())
	}
	if rec := get(handler, "/assets/app-123.js"); rec.Code != http.StatusOK {
		t.Fatalf("external asset = %d", rec.Code)
	}
}
