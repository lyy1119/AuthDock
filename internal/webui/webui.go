// Package webui serves the compiled React applications.
//
// The Vite bundle is deployed separately from the executable.
package webui

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Open validates an external bundle and resolves it to an absolute directory.
func Open(dir string) (fs.FS, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("webui: resolve dist directory: %w", err)
	}
	assets := os.DirFS(absolute)
	for _, name := range []string{"index.html", "portal.html", "sw.js", "manifest.webmanifest", "icon-192.png", "icon-512.png"} {
		info, err := fs.Stat(assets, name)
		if err != nil {
			return nil, fmt.Errorf("webui: %s/%s: %w (install the matching web-dist release asset)", absolute, name, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return nil, fmt.Errorf("webui: invalid %s in %s", name, absolute)
		}
	}
	entries, err := fs.ReadDir(assets, "assets")
	if err != nil {
		return nil, fmt.Errorf("webui: read assets directory in %s: %w", absolute, err)
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			return assets, nil
		}
	}
	return nil, fmt.Errorf("webui: empty assets directory in %s", absolute)
}

// NewSPAHandler serves a single-page application from fsys.
//
// Requests for a file that exists are served directly; anything else falls back
// to index.html so client-side routes deep-link correctly. A request that names
// a missing file with an extension is a genuine 404 instead, because answering
// it with HTML turns a missing asset into a confusing MIME type error in the
// browser.
func NewSPAHandler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." {
			serveIndex(w, r, fsys)
			return
		}

		if info, err := fs.Stat(fsys, name); err == nil && !info.IsDir() {
			if strings.HasPrefix(name, "assets/") && name != "assets/authdock-return.js" {
				// Asset names carry a content hash, so they never change.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			files.ServeHTTP(w, r)
			return
		}

		if ext := path.Ext(name); ext != "" && ext != ".html" {
			http.NotFound(w, r)
			return
		}
		serveIndex(w, r, fsys)
	})
}

// serveIndex writes index.html, letting ServeContent handle HEAD and ranges.
func serveIndex(w http.ResponseWriter, r *http.Request, fsys fs.FS) {
	data, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		http.Error(w, "the frontend bundle is missing index.html", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(data))
}
