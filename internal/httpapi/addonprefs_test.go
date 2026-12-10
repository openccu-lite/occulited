package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hobbyquaker/occulited/internal/auth"
)

// occulited task 234: an addon's own settings per account.
func TestAddonPreferencesRoutes(t *testing.T) {
	dir := t.TempDir()
	store, err := auth.Open(dir, auth.Options{SessionDir: filepath.Join(dir, "s")})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a := &AuthAPI{Store: store, Addons: func() map[string]string { return map[string]string{"devices": "Devices", "logic": "Logic"} }}
	a.Register(mux)
	srv := httptest.NewServer(a.Middleware(mux))
	t.Cleanup(srv.Close)
	if st, _, _ := do(t, srv, "POST", "/api/auth/v1/setup", `{"username":"admin","password":"secret123"}`, nil); st != 200 {
		t.Fatalf("setup: %d", st)
	}
	admin := map[string]string{"Cookie": CookieName + "=" + cookieOf(t, srv, `{"username":"admin","password":"secret123"}`)}
	if st, _, _ := do(t, srv, "POST", "/api/auth/v1/users", `{"username":"bob","password":"secret123","role":"user"}`, admin); st != 201 {
		t.Fatalf("create bob: %d", st)
	}
	bobSID := cookieOf(t, srv, `{"username":"bob","password":"secret123"}`)
	bob := map[string]string{"Cookie": CookieName + "=" + bobSID}
	const p = "/api/auth/v1/me/addon-preferences/"

	if st, _, _ := do(t, srv, "GET", p+"devices", "", nil); st != 401 {
		t.Fatalf("no session: %d", st)
	}
	if st, _, raw := do(t, srv, "GET", p+"devices", "", bob); st != 200 || raw != "{}\n" {
		t.Fatalf("fresh: %d %q", st, raw)
	}
	// a plain user keeps their own; read back compact
	if st, _, raw := do(t, srv, "PUT", p+"devices", `{"expert": true, "list": {"sort": "name"}}`, bob); st != 200 || raw != `{"expert":true,"list":{"sort":"name"}}`+"\n" {
		t.Fatalf("put: %d %s", st, raw)
	}
	// the addon's daemon, on the session's behalf: the session id as Bearer
	if st, _, raw := do(t, srv, "GET", p+"devices", "", map[string]string{"Authorization": "Bearer " + bobSID}); st != 200 || raw != `{"expert":true,"list":{"sort":"name"}}`+"\n" {
		t.Fatalf("bearer: %d %s", st, raw)
	}
	// another addon's, another account's: their own
	for _, c := range []struct {
		path string
		who  map[string]string
	}{{p + "logic", bob}, {p + "devices", admin}} {
		if _, _, raw := do(t, srv, "GET", c.path, "", c.who); raw != "{}\n" {
			t.Fatalf("%s: %s", c.path, raw)
		}
	}
	// not installed, refused bodies, too large
	if st, out, _ := do(t, srv, "GET", p+"gone", "", bob); st != 404 || out["error"] != "unknown-addon" {
		t.Fatalf("gone: %d %v", st, out)
	}
	if st, out, _ := do(t, srv, "PUT", p+"gone", `{"a":1}`, bob); st != 404 || out["error"] != "unknown-addon" {
		t.Fatalf("put gone: %d %v", st, out)
	}
	for _, bad := range []string{`[]`, `"x"`, `null`, `{"a":`, ``} {
		if st, out, _ := do(t, srv, "PUT", p+"devices", bad, bob); st != 422 || out["error"] != "invalid-body" {
			t.Fatalf("%q: %d %v", bad, st, out)
		}
	}
	big := `{"x":"` + strings.Repeat("a", auth.MaxAddonPreferenceBytes) + `"}`
	if st, out, _ := do(t, srv, "PUT", p+"devices", big, bob); st != 422 || out["error"] != "invalid-body" {
		t.Fatalf("big: %d %v", st, out)
	}
	if st, out, _ := do(t, srv, "PUT", p+"devices", `{"x":"`+strings.Repeat("a", 4*auth.MaxAddonPreferenceBytes)+`"}`, bob); st != 413 || out["error"] != "too-large" {
		t.Fatalf("huge: %d %v", st, out)
	}
	// the account list does not carry them
	if _, _, raw := do(t, srv, "GET", "/api/auth/v1/users", "", admin); strings.Contains(raw, "expert") {
		t.Fatalf("users list: %s", raw)
	}
	// the uninstall drops them; an empty object removes them too
	store.ForgetAddon("devices")
	if _, _, raw := do(t, srv, "GET", p+"devices", "", bob); raw != "{}\n" {
		t.Fatalf("after uninstall: %s", raw)
	}
	if st, _, raw := do(t, srv, "PUT", p+"devices", `{}`, bob); st != 200 || raw != "{}\n" {
		t.Fatalf("empty: %d %s", st, raw)
	}
}

// Auth mode off: no account to keep them with.
func TestAddonPreferencesAuthOff(t *testing.T) {
	dir := t.TempDir()
	store, err := auth.Open(dir, auth.Options{SessionDir: filepath.Join(dir, "s")})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a := &AuthAPI{Store: store, Off: true}
	a.Register(mux)
	srv := httptest.NewServer(a.Middleware(mux))
	t.Cleanup(srv.Close)
	if st, _, raw := do(t, srv, "GET", "/api/auth/v1/me/addon-preferences/devices", "", nil); st != 200 || raw != "{}\n" {
		t.Fatalf("anonymous get: %d %q", st, raw)
	}
	if st, out, _ := do(t, srv, "PUT", "/api/auth/v1/me/addon-preferences/devices", `{"expert":true}`, nil); st != 409 || out["error"] != "no-account" {
		t.Fatalf("anonymous put: %d %v", st, out)
	}
	if st, out, _ := do(t, srv, "PUT", "/api/auth/v1/me/addon-preferences/Bad%20Id", `{"expert":true}`, nil); st != 422 || out["error"] != "invalid-body" {
		t.Fatalf("bad id: %d %v", st, out)
	}
}
