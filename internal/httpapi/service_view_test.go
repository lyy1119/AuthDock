package httpapi

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestReturnButton(t *testing.T) {
	env := newGatewayEnv(t, false)
	const html = `<!doctype html><html><head><title>App</title></HEAD><body>hello</body></html>`
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("ETag", `"upstream"`)
		switch r.URL.Path {
		case "/download":
			w.Header().Set("Content-Disposition", "attachment")
		case "/raw":
			w.Header().Set("Cache-Control", "no-transform")
		case "/json":
			w.Header().Set("Content-Type", "application/json")
		case "/gzip":
			if r.Header.Get("Accept-Encoding") == "gzip" {
				w.Header().Set("Content-Encoding", "gzip")
				z := gzip.NewWriter(w)
				defer z.Close()
				io.WriteString(z, html)
				return
			}
		}
		io.WriteString(w, html)
	}))
	defer up.Close()
	env.gate(t, "calendar", up.URL, "", "app/calendar", nil)
	env.gate(t, "notes", up.URL, "notes", "", nil)
	c := env.login(t, "alice", alicePassword, "")
	for _, tc := range []struct {
		host, path, dest string
		inject           bool
	}{
		{"", "/app/calendar/", "document", true},
		{"", "/app/calendar/gzip", "document", true},
		{"", "/app/calendar/download", "document", false},
		{"", "/app/calendar/json", "document", false},
		{"", "/app/calendar/raw", "document", false},
		{"", "/app/calendar/", "empty", false},
		{"notes.", "/", "document", false},
	} {
		r := requestAt(env.handler, "GET", tc.host+gatewayDomainName, tc.path, c, map[string]string{"Sec-Fetch-Dest": tc.dest, "Accept-Encoding": "br, gzip"})
		want := html
		if tc.inject {
			want = strings.Replace(html, "</HEAD>", returnScript+"</HEAD>", 1)
			if r.Header().Get("ETag") != "" {
				t.Error("stale ETag")
			}
		}
		if n := r.Header().Get("Content-Length"); n != "" && n != strconv.Itoa(len(want)) {
			t.Errorf("bad size %s", n)
		}
		if r.Code != 200 || r.Body.String() != want {
			t.Errorf("%+v: %d %s", tc, r.Code, r.Body.String())
		}
	}
}
