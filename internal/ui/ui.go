// Package ui serves the built Svelte admin UI embedded into the binary (D-21): it is the box's
// shell (D-18). A build without ui/dist (a bare `go build` in development) serves a placeholder.
package ui

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
)

//go:embed all:dist
var dist embed.FS

// The shell's Content-Security-Policy and Permissions-Policy (openccu-lite task 259, D-78's F-5):
// one file, header lines, embedded here and read by the UI's Playwright stub (ui/test/stub), so
// the suite runs every page under exactly this policy (ui/test/e2e/csp.spec.ts fails on a
// violation). They go on the shell's own answers alone - the page, its assets, the client-side
// routes - and not on the API, not on an addon's pages under /addons/ (the CCU's conventions:
// inline scripts, their own styles) and not on a path an addon's lighttpd drop-in claims outside
// /addons/, which is why occulited sets them rather than lighttpd's fragment: a header added to
// "everything but /api and /addons" there would reach those too. What the shell needs: scripts and
// styles from its origin, style attributes ('unsafe-inline' for styles alone - Svelte writes
// style="" into its templates; no inline script anywhere), images from itself and data: (the
// favicon), connections to itself (fetch, EventSource), frames from itself (the addon pages),
// framed by itself alone (X-Frame-Options' successor), forms to itself, no plugins, no <base>. The
// camera is the shell's own (the QR scanner for device keys, task 154); the microphone nobody's.
// Geolocation (occulited task 192) is the origin's, and the shell hands it to the addon frames alone
// with allow="geolocation" (an addon page such as Logic's map asks for the browser's location); the
// shell itself never asks, and a frame of another origin never gets it.
//
//go:embed csp.txt
var policyFile string

// Policy is the shell's security headers, by name, as csp.txt has them.
var Policy = parsePolicy(policyFile)

func parsePolicy(s string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		if name, value, ok := strings.Cut(line, ": "); ok && name != "" {
			out[strings.TrimSpace(name)] = strings.TrimSpace(value)
		}
	}
	return out
}

// ShellHeader marks an answer as the shell's own (openccu-lite task 505): the App's service worker
// keeps only answers that carry it. The same origin is the recovery system's while it runs - its
// lighttpd serves its own page there over HTTPS now - and a worker that kept any 200 of a navigation
// would store that page as the App's shell.
const ShellHeader = "X-Occulited-Shell"

func setPolicy(w http.ResponseWriter) {
	for name, value := range Policy {
		w.Header().Set(name, value)
	}
	w.Header().Set(ShellHeader, "1")
}

// Handler returns the SPA handler: static files from dist, index.html for every other path so
// the client-side router owns navigation, and the placeholder when nothing was built.
func Handler() http.Handler {
	sub, _ := fs.Sub(dist, "dist")
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			setPolicy(w)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(placeholder))
		})
	}
	files := http.FileServer(http.FS(sub))
	// task 212: the compressed copies are made now, in the background, so the first page load does
	// not wait for them (a second on a Pi 3)
	go warmGzip(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setPolicy(w) // on every answer of the shell, the 404 for a missing file included
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(sub, p); err != nil {
			// B-150: a missing file is a 404, never the app shell - a client asking for a device
			// picture under /config/img took the HTML page for the picture
			if isStaticFile(p) {
				http.NotFound(w, r)
				return
			}
			// client-side route: serve the app shell, never cached
			r.URL.Path = "/"
			w.Header().Set("Cache-Control", "no-store")
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		// task 193: the manifest's own type (Go's table has none), and the worker's scope is the root
		switch path.Ext(p) {
		case ".webmanifest":
			w.Header().Set("Content-Type", "application/manifest+json")
		case ".js":
			if p == "sw.js" {
				w.Header().Set("Service-Worker-Allowed", "/")
			}
		}
		if serveGzip(w, r, sub, p) {
			return
		}
		files.ServeHTTP(w, r)
	})
}

// staticExt are the extensions of files, never of a client-side route (B-150).
var staticExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".ico": true,
	".css": true, ".js": true, ".mjs": true, ".map": true, ".json": true, ".xml": true, ".txt": true,
	".woff": true, ".woff2": true, ".ttf": true, ".webmanifest": true,
	// the WebUI's DEVDB.tcl (openccu-lite task 331): lighttpd serves it, never the shell
	".tcl": true,
}

// spaPrefixes are the client-side routes that carry an id in their path - an addon's id may end
// in ".js" - so they keep the app shell whatever their extension.
var spaPrefixes = []string{"addon-settings/", "addons/", "catalog/", "system/", "account/", "settings/"}

func isStaticFile(p string) bool {
	for _, pre := range spaPrefixes {
		if strings.HasPrefix(p, pre) {
			return false
		}
	}
	return staticExt[strings.ToLower(path.Ext(p))]
}

const placeholder = `<!doctype html><meta charset="utf-8"><title>occulited</title>
<style>body{font:15px system-ui,sans-serif;margin:3rem auto;max-width:36rem;color:#222;background:#fafafa}code{background:#eee;padding:.1em .3em;border-radius:3px}</style>
<h1>occulited</h1><p>The web UI is not part of this build. Build it with <code>cd ui &amp;&amp; npm ci &amp;&amp; npm run build</code> and rebuild the binary, or use the API directly: <code>/api/meta/v1/version</code>, <code>/api/system/v1/status</code>.</p>`

// occulited task 212: the bundle goes out gzip-compressed (the main script 2.6 MB, about a quarter
// of that compressed) to every browser that accepts it. It is compressed once per process, on its
// first request, and kept in memory: on a 1 GB Pi 3 the binary's embedded bundle is evicted from the
// page cache in a quiet spell and was read again from the SD card at the next page load; the
// compressed copy is a quarter of it, and when it is swapped it comes back from zram, not the card.
// Nothing is precompressed at build time: CI checks the committed dist against a fresh build, and a
// compressor's output may differ between machines.

// gzipMin is the smallest file worth compressing.
const gzipMin = 1024

var gzipped sync.Map // asset path -> []byte (nil: not worth it)

// compressible: the text assets under assets/ (the scripts, the styles).
func compressible(p string) bool {
	if !strings.HasPrefix(p, "assets/") {
		return false
	}
	switch path.Ext(p) {
	case ".js", ".css", ".mjs", ".json", ".svg":
		return true
	}
	return false
}

// acceptsGzip: the request's Accept-Encoding names gzip (and not with q=0).
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		q := strings.ReplaceAll(params, " ", "")
		return !(q == "q=0" || strings.HasPrefix(q, "q=0.0") && strings.Trim(q[3:], "0.") == "")
	}
	return false
}

// gzipOf is the compressed asset, made on first use; nil when it is not worth it.
func gzipOf(sub fs.FS, p string) []byte {
	if v, ok := gzipped.Load(p); ok {
		return v.([]byte)
	}
	raw, err := fs.ReadFile(sub, p)
	var out []byte
	if err == nil && len(raw) >= gzipMin {
		var b bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		_, _ = zw.Write(raw)
		_ = zw.Close()
		if b.Len() < len(raw) {
			out = b.Bytes()
		}
	}
	v, _ := gzipped.LoadOrStore(p, out)
	return v.([]byte)
}

// serveGzip answers a compressible asset compressed when the client accepts gzip; false leaves
// the answer to the file server. A Range request is left to it too (ranges of the plain file).
func serveGzip(w http.ResponseWriter, r *http.Request, sub fs.FS, p string) bool {
	if !compressible(p) {
		return false
	}
	w.Header().Add("Vary", "Accept-Encoding")
	if r.Header.Get("Range") != "" || !acceptsGzip(r) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	gz := gzipOf(sub, p)
	if gz == nil {
		return false
	}
	h := w.Header()
	if ct := mime.TypeByExtension(path.Ext(p)); ct != "" {
		h.Set("Content-Type", ct)
	}
	h.Set("Content-Encoding", "gzip")
	h.Set("Content-Length", strconv.Itoa(len(gz)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(gz)
	}
	return true
}

// warmGzip compresses every compressible asset once, at the start.
func warmGzip(sub fs.FS) {
	ents, err := fs.ReadDir(sub, "assets")
	if err != nil {
		return
	}
	for _, e := range ents {
		if p := "assets/" + e.Name(); !e.IsDir() && compressible(p) {
			gzipOf(sub, p)
		}
	}
}
