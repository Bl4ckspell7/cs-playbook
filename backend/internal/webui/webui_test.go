package webui

import (
	"crypto/sha256"
	"encoding/base64"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// Like a build: the theme script and SvelteKit's bootstrap inline, plus a script with src.
const page = `<!doctype html><html><head><script>
  theme();
</script><script src="/_app/x.js"></script></head>` +
	`<body><div style="display: contents"><script>{ boot(); }</script></div></body></html>`

func build() fstest.MapFS {
	return fstest.MapFS{
		"200.html":                      {Data: []byte(page)},
		"favicon.svg":                   {Data: []byte("<svg/>")},
		"manifest.webmanifest":          {Data: []byte("{}")},
		"_app/version.json":             {Data: []byte(`{"version":"1"}`)},
		"_app/immutable/entry/start.js": {Data: []byte("export {}")},
	}
}

func get(t *testing.T, h http.Handler, method, target string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	maps.Copy(req.Header, header)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cspHash(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func TestRoutes(t *testing.T) {
	h, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		target, cache string
		status        int
		page          bool
	}{
		{"/", "no-cache", 200, true},
		{"/library", "no-cache", 200, true},
		{"/s/northline/lineups/", "no-cache", 200, true},
		{"/200.html", "no-cache", 200, true},
		{"/_app/immutable/entry/start.js", "public, max-age=31536000, immutable", 200, false},
		{"/_app/version.json", "no-cache", 200, false},
		{"/favicon.svg", "no-cache", 200, false},
		{"/_app/immutable/entry/gone.js", "", 404, false},
		{"/_app/", "", 404, false},
		{"/missing.png", "", 404, false},
	} {
		rec := get(t, h, http.MethodGet, tc.target, nil)
		csp := rec.Header().Get("Content-Security-Policy")
		if rec.Code != tc.status || rec.Header().Get("Cache-Control") != tc.cache || (csp != "") != tc.page {
			t.Errorf("%s: status %d, Cache-Control %q, CSP set %v; want %d, %q, %v",
				tc.target, rec.Code, rec.Header().Get("Cache-Control"), csp != "", tc.status, tc.cache, tc.page)
		}
		if tc.page && !strings.Contains(rec.Body.String(), "boot()") {
			t.Errorf("%s: not the app page: %q", tc.target, rec.Body)
		}
	}
}

func TestContentTypes(t *testing.T) {
	h, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]string{
		"/":                              "text/html; charset=utf-8",
		"/manifest.webmanifest":          "application/manifest+json",
		"/favicon.svg":                   "image/svg+xml",
		"/_app/immutable/entry/start.js": "text/javascript; charset=utf-8",
	} {
		if got := get(t, h, http.MethodGet, target, nil).Header().Get("Content-Type"); got != want {
			t.Errorf("%s: Content-Type %q, want %q", target, got, want)
		}
	}
}

func TestPolicyAllowsExactlyTheInlineScripts(t *testing.T) {
	h, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	csp := get(t, h, http.MethodGet, "/", nil).Header().Get("Content-Security-Policy")
	want := "script-src 'self' " + cspHash("\n  theme();\n") + " " + cspHash("{ boot(); }") + ";"
	if !strings.Contains(csp, want) {
		t.Errorf("CSP %q\nlacks %q", csp, want)
	}
	for _, directive := range []string{"default-src 'self'", "object-src 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP %q lacks %q", csp, directive)
		}
	}
}

func TestPageRevalidation(t *testing.T) {
	h, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	first := get(t, h, http.MethodGet, "/", nil)
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag on the app page")
	}
	again := get(t, h, http.MethodGet, "/library", http.Header{"If-None-Match": {etag}})
	if again.Code != http.StatusNotModified {
		t.Errorf("with the same ETag: status %d, want 304", again.Code)
	}
	head := get(t, h, http.MethodHead, "/", nil)
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD: status %d with %d bytes, want 200 and no body", head.Code, head.Body.Len())
	}
}

func TestOnlyReads(t *testing.T) {
	h, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, h, http.MethodPost, "/library", nil)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST: status %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestTheAPIKeepsItsPaths(t *testing.T) {
	ui, err := New(build())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	mux.Handle("/", ui)
	for _, target := range []string{"/api/v1/meta", "/api/nope", "/healthz"} {
		if rec := get(t, mux, http.MethodGet, target, nil); rec.Code != http.StatusTeapot {
			t.Errorf("%s reached the web app (status %d)", target, rec.Code)
		}
	}
}

func TestNeedsTheAppPage(t *testing.T) {
	files := build()
	delete(files, "200.html")
	if _, err := New(files); err == nil {
		t.Error("New without 200.html: no error")
	}
}
