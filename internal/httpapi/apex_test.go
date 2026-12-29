package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestAdminApexRoutes(t *testing.T) {
	env := newTestEnv(t)
	cookie := adminCookie(t, env)
	body := map[string]string{"name": "Music", "from": "127.0.0.1:8000"}
	for _, path := range []string{"", "/", "*", "/api/session", "login", "/assets/a", "favicon.ico", "apple-touch-icon.png", "sw.js", "/app/../api", "/app//foo", "admin/abc"} {
		body["to_suffix"] = path
		if rec := doJSON(t, env, "POST", "/api/admin/gates", cookie, body); rec.Code != 400 {
			t.Fatalf("accepted %q: %d", path, rec.Code)
		}
	}
	body["to_suffix"] = "/app/music/"
	rec := doJSON(t, env, "POST", "/api/admin/gates", cookie, body)
	var created adminGateResponse
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &created) != nil || created.Gate.ToPrefix != "" || created.Gate.ToSuffix != "app/music" {
		t.Fatal(rec.Body.String())
	}
	body["to_suffix"] = "app/music"
	if rec := doJSON(t, env, "POST", "/api/admin/gates", cookie, body); rec.Code != 409 {
		t.Fatalf("duplicate: %d", rec.Code)
	}
	for _, prefix := range []string{"music", ""} {
		body["to_prefix"] = prefix
		rec = doJSON(t, env, "PATCH", "/api/admin/gates/"+strconv.FormatInt(created.Gate.ID, 10), cookie, body)
		if rec.Code != 200 {
			t.Fatal(rec.Body.String())
		}
	}
}

func TestApexProxy(t *testing.T) {
	env := newGatewayEnv(t, false)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Mount", r.Header.Get("X-Forwarded-Prefix"))
		if r.URL.Path == "/redirect" {
			w.Header().Set("Location", "/inbox?a=1")
			w.WriteHeader(302)
			return
		}
		if r.URL.Path == "/absolute" {
			w.Header().Set("Location", "http://"+r.Host+"/inbox")
			w.WriteHeader(302)
			return
		}
		_, _ = w.Write([]byte(r.URL.RequestURI()))
	}))
	defer up.Close()
	alice := env.userID(t, "alice")
	env.gate(t, "shared", up.URL, "*", "", nil)
	env.gate(t, "music", up.URL, "", "/app/music", &alice)
	a := env.login(t, "alice", alicePassword, "")
	b := env.login(t, "bob", bobPassword, "")
	get := func(path string, c *http.Cookie) *httptest.ResponseRecorder {
		return requestAt(env.handler, "GET", gatewayDomainName, path, c, map[string]string{"X-Forwarded-Proto": "https"})
	}
	login, _ := url.Parse(get("/app/music/play?x=1", nil).Header().Get("Location"))
	if login.Path != "/login" || login.Query().Get("return_to") != "https://"+gatewayDomainName+"/app/music/play?x=1" {
		t.Fatal(login)
	}
	if get("/app/music", b).Code != 404 || get("/app/musical", a).Code != 404 {
		t.Fatal("subdomain wildcard matched apex or path escaped scope")
	}
	for path, want := range map[string]string{"/app/music": "/", "/app/music/": "/", "/app/music/a%2Fb?q=1": "/a%2Fb?q=1"} {
		rec := get(path, a)
		if rec.Code != 200 || rec.Body.String() != want || rec.Header().Get("Mount") != "/app/music" {
			t.Fatalf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	for path, want := range map[string]string{"redirect": "inbox?a=1", "absolute": "inbox"} {
		rec := get("/app/music/"+path, a)
		if rec.Header().Get("Location") != "https://"+gatewayDomainName+"/app/music/"+want {
			t.Fatal(rec.Header())
		}
	}
	if !strings.Contains(get("/api/session", a).Body.String(), "https://"+gatewayDomainName+"/app/music/") {
		t.Fatal("missing launch URL")
	}
}

func TestAdminCSPOption(t *testing.T) {
	env := newTestEnv(t)
	cookie := adminCookie(t, env)
	body := map[string]any{"name": "DSH", "from": "127.0.0.1:3080", "to_prefix": "dsh", "pass_csp": true}
	rec := doJSON(t, env, "POST", "/api/admin/gates", cookie, body)
	var created adminGateResponse
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &created) != nil || !created.Gate.PassCSP {
		t.Fatal(rec.Body.String())
	}
	body["pass_csp"] = false
	rec = doJSON(t, env, "PATCH", "/api/admin/gates/"+strconv.FormatInt(created.Gate.ID, 10), cookie, body)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pass_csp":false`) {
		t.Fatal(rec.Body.String())
	}
}
