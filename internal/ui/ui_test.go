package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// B-150: a missing file is a 404; a client-side route and the root still get the app shell.
//
// openccu-lite task 331: the system ships the WebUI's device pictures, DEVDB.tcl, stringtable_de.txt
// and translate.lang*.js at the CCU's paths, and lighttpd serves them itself (the fork's lite
// webui.conf), so those URLs never reach the shell. Should one reach it anyway - a lighttpd without
// that block, the development server - it is a 404 here, never the app shell in place of the file.
func TestMissingFileIsNotTheAppShell(t *testing.T) {
	h := Handler()
	for _, c := range []struct {
		path  string
		code  int
		shell bool
	}{
		{"/", 200, true},
		{"/system/interfaces", 200, true},
		{"/addons/catalog", 200, true},
		{"/addon-settings/hm2mqtt.js", 200, true},
		{"/catalog/ioBroker.json", 200, true},
		{"/config/img/devices/50/5_hm-cc-tc_thumb.png", 404, false},
		{"/config/img/devices/250/coupling/c_1.png", 404, false},
		{"/config/devdescr/DEVDB.tcl", 404, false},
		{"/config/stringtable_de.txt", 404, false},
		{"/webui/js/lang/de/translate.lang.js", 404, false},
		{"/assets/gone-1234.js", 404, false},
		{"/favicon-missing.ICO", 404, false},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		shell := strings.Contains(strings.ToLower(rec.Body.String()), "<!doctype html")
		if rec.Code != c.code || shell != c.shell {
			t.Errorf("%s: %d (shell %v), want %d (shell %v)", c.path, rec.Code, shell, c.code, c.shell)
		}
	}
}

// openccu-lite task 259: every answer of the shell carries the policy of csp.txt - the page, the
// client-side routes, an asset, a 404 - and the policy has what the audit asked for.
func TestShellPolicy(t *testing.T) {
	csp, ok := Policy["Content-Security-Policy"]
	if !ok || Policy["Permissions-Policy"] == "" || len(Policy) != 2 {
		t.Fatalf("csp.txt: %v", Policy)
	}
	for _, want := range []string{"default-src 'self'", "script-src 'self';", "frame-ancestors 'self'", "object-src 'none'", "base-uri 'self'", "form-action 'self'", "connect-src 'self'", "frame-src 'self'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("the policy lacks %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "unsafe-eval") || strings.Contains(strings.SplitN(csp+";", "style-src", 2)[0], "unsafe-inline") {
		t.Errorf("scripts must never be inline or evaluated: %s", csp)
	}
	// occulited task 192: the location for the origin (the addon frames), never for another origin
	if !strings.Contains(Policy["Permissions-Policy"], "camera=(self)") || !strings.Contains(Policy["Permissions-Policy"], "microphone=()") || !strings.Contains(Policy["Permissions-Policy"], "geolocation=(self)") {
		t.Errorf("Permissions-Policy: %s", Policy["Permissions-Policy"])
	}
	h := Handler()
	for _, p := range []string{"/", "/system/interfaces", "/addon-settings/x", "/app.webmanifest", "/assets/gone-1234.js", "/favicon-missing.ICO"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Header().Get("Content-Security-Policy") != csp || rec.Header().Get("Permissions-Policy") != Policy["Permissions-Policy"] {
			t.Errorf("%s (%d): headers %v", p, rec.Code, rec.Header())
		}
		// task 505: the service worker keeps only what carries the shell's mark
		if rec.Header().Get(ShellHeader) != "1" {
			t.Errorf("%s (%d): no %s: %v", p, rec.Code, ShellHeader, rec.Header())
		}
	}
}

// occulited task 212: the scripts and styles go out gzip-compressed to a client that accepts it,
// plain to one that does not or asks for a range; the content is the same.
func TestAssetsGzip(t *testing.T) {
	sub, _ := fs.Sub(dist, "dist")
	ents, err := fs.ReadDir(sub, "assets")
	if err != nil {
		t.Skip("no built UI")
	}
	var js string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".js") {
			if info, _ := e.Info(); info != nil && info.Size() > 4096 {
				js = "assets/" + e.Name()
				break
			}
		}
	}
	if js == "" {
		t.Skip("no script in the build")
	}
	raw, _ := fs.ReadFile(sub, js)
	h := Handler()
	get := func(enc, rng string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/"+js, nil)
		if enc != "" {
			req.Header.Set("Accept-Encoding", enc)
		}
		if rng != "" {
			req.Header.Set("Range", rng)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for range 2 { // the second answer comes from the kept copy
		rec := get("br, gzip, deflate", "")
		if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" || !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") ||
			!strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") || rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
			t.Fatalf("%d %v", rec.Code, rec.Header())
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(zr)
		if !bytes.Equal(got, raw) || rec.Body.Len() != 0 {
			t.Fatalf("decompressed %d bytes, want %d", len(got), len(raw))
		}
	}
	for _, c := range []struct{ enc, rng string }{{"", ""}, {"identity", ""}, {"gzip;q=0", ""}, {"gzip", "bytes=0-9"}} {
		rec := get(c.enc, c.rng)
		if rec.Header().Get("Content-Encoding") != "" {
			t.Fatalf("%+v: compressed", c)
		}
		if c.rng == "" && !bytes.Equal(rec.Body.Bytes(), raw) {
			t.Fatalf("%+v: plain body differs", c)
		}
	}
	// HEAD: the headers alone; index.html is never compressed
	req := httptest.NewRequest("HEAD", "/"+js, nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") == "" {
		t.Fatalf("HEAD %v %d", rec.Header(), rec.Body.Len())
	}
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatal("the page itself compressed")
	}
	for _, c := range []struct {
		h  string
		ok bool
	}{{"gzip", true}, {"GZIP", true}, {"deflate, gzip;q=0.5", true}, {"gzip;q=0", false}, {"gzip; q=0.000", false}, {"br", false}, {"", false}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Encoding", c.h)
		if acceptsGzip(r) != c.ok {
			t.Errorf("%q: %v", c.h, !c.ok)
		}
	}
}
