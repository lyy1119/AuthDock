package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lyy1119/AuthDock/internal/store"
)

func TestAccountPreferences(t *testing.T) {
	env := newGatewayEnv(t, false)
	alice := env.userID(t, "alice")
	gate := env.gate(t, "music", "127.0.0.1:9000", "", "app/music", &alice)
	a := env.login(t, "alice", alicePassword, "")
	b := env.login(t, "bob", bobPassword, "")
	prefs := portalPreferences{"#11665f", []string{"工作"}, map[int64]string{gate.ID: "工作"}}
	save := func(cookie *http.Cookie, name string, want int) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"preferences": prefs, "username": name})
		req := httptest.NewRequest("PUT", "https://"+gatewayDomainName+"/api/preferences", bytes.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("save %s: %d %s", name, rec.Code, rec.Body)
		}
	}
	read := func(cookie *http.Cookie) *portalPreferences {
		t.Helper()
		rec := requestAt(env.handler, "GET", gatewayDomainName, "/api/session", cookie, nil)
		var result portalSessionResponse
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
			t.Fatal(rec.Code)
		}
		return result.Preferences
	}
	save(nil, "alice", 401)
	save(b, "alice", 400)
	save(b, "bob", 400)
	save(a, "alice", 200)
	prefs.Color = "bad"
	save(a, "alice", 400)
	prefs.Color = "#000000"
	prefs.Categories = []string{"未分类"}
	save(a, "alice", 400)
	prefs.Categories = []string{"工作", "工作"}
	save(a, "alice", 400)
	reopened := read(env.login(t, "alice", alicePassword, ""))
	if reopened == nil || reopened.Color != "#11665f" || reopened.Assignments[gate.ID] != "工作" || read(b) != nil {
		t.Fatal("incorrect preference scope")
	}
	ctx := context.Background()
	if err := env.db.DeleteGate(ctx, gate.ID); err != nil {
		t.Fatal(err)
	}
	if len(read(a).Assignments) != 0 {
		t.Fatal("stale assignment")
	}
	if err := env.db.DeleteUser(ctx, alice); err != nil {
		t.Fatal(err)
	}
	if value, err := env.db.Setting(ctx, store.PortalPreferencesKey(alice)); err != nil || value != "" {
		t.Fatal("orphaned preferences")
	}
}
