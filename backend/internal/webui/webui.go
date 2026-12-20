// Package webui serves the built single-page app: hashed assets with a year-long cache lifetime,
// other files revalidated on every use, and the app's fallback page, under a content security policy,
// for every other path.
package webui

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// fallback is the page adapter-static writes for every route of the app.
const fallback = "200.html"

// immutable holds the files whose names carry a content hash: a new build gives them new names.
const immutable = "_app/immutable/"

type handler struct {
	files fs.FS
	serve http.Handler
	page  []byte
	etag  string
	csp   string
}

// New returns a handler for files, a SvelteKit adapter-static build. Mount it at "/": more specific
// patterns, such as /api/ and the health checks, still win.
func New(files fs.FS) (http.Handler, error) {
	page, err := fs.ReadFile(files, fallback)
	if err != nil {
		return nil, fmt.Errorf("webui: read the app page: %w", err)
	}
	hashes, err := inlineScriptHashes(page)
	if err != nil {
		return nil, fmt.Errorf("webui: hash the app page's inline scripts: %w", err)
	}
	sum := sha256.Sum256(page)
	return &handler{
		files: files,
		serve: http.FileServerFS(files),
		page:  page,
		etag:  `"` + base64.RawURLEncoding.EncodeToString(sum[:16]) + `"`,
		csp:   contentSecurityPolicy(hashes),
	}, nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || name == fallback {
		h.servePage(w, r)
		return
	}
	info, err := fs.Stat(h.files, name)
	switch {
	case err == nil && info.IsDir():
		http.NotFound(w, r) // no listings of the build
	case err == nil:
		h.serveFile(w, r, name)
	case strings.HasPrefix(name, "_app/") || path.Ext(name) != "":
		// A missing asset: the app page in its place would only fail to parse as one.
		http.NotFound(w, r)
	default:
		h.servePage(w, r) // a route of the app
	}
}

// contentTypes covers what Go's mime package doesn't know; it would sniff text/plain.
var contentTypes = map[string]string{".webmanifest": "application/manifest+json"}

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, name string) {
	if ct, ok := contentTypes[path.Ext(name)]; ok {
		w.Header().Set("Content-Type", ct)
	}
	if strings.HasPrefix(name, immutable) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	h.serve.ServeHTTP(w, r)
}

// servePage answers with the app page, revalidated by its ETag so a new build reaches the browser.
func (h *handler) servePage(w http.ResponseWriter, r *http.Request) {
	hd := w.Header()
	hd.Set("Content-Type", "text/html; charset=utf-8")
	hd.Set("Cache-Control", "no-cache")
	hd.Set("ETag", h.etag)
	hd.Set("Content-Security-Policy", h.csp)
	http.ServeContent(w, r, fallback, time.Time{}, bytes.NewReader(h.page))
}

// inlineScriptHashes returns the CSP source of every inline script in page: SvelteKit's bootstrap
// and the theme script of app.html, whatever their content after a build.
func inlineScriptHashes(page []byte) ([]string, error) {
	var hashes []string
	z := html.NewTokenizer(bytes.NewReader(page))
	inScript := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			if errors.Is(z.Err(), io.EOF) {
				return hashes, nil
			}
			return nil, z.Err()
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			inScript = string(name) == "script" && !hasSrc(z, hasAttr)
		case html.TextToken:
			if inScript {
				// The raw text, exactly as the browser hashes it.
				sum := sha256.Sum256(z.Raw())
				hashes = append(hashes, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
				inScript = false
			}
		default:
			inScript = false
		}
	}
}

func hasSrc(z *html.Tokenizer, hasAttr bool) bool {
	for hasAttr {
		var key []byte
		key, _, hasAttr = z.TagAttr()
		if string(key) == "src" {
			return true
		}
	}
	return false
}

func contentSecurityPolicy(scriptHashes []string) string {
	return strings.Join([]string{
		"default-src 'self'",
		strings.Join(append([]string{"script-src 'self'"}, scriptHashes...), " "),
		// Svelte transitions and bits-ui's positioning write inline styles.
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob:",
		"font-src 'self'",
		"connect-src 'self'",
		"manifest-src 'self'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}
