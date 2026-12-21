package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/httpapi"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/apitest"
)

// newClient serves the API behind the request id middleware, as serve does. Its identity module has
// no store: these tests never get past the security check to one. The identity module's own tests
// cover its operations against Postgres.
func newClient(t *testing.T, build buildinfo.Info) (*apitest.Client, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	svc, err := app.New(app.Options{PublicURL: "https://cs.example.org", Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHandler(Deps{Logger: logger, Build: build, Identity: httpapi.New(svc, httpapi.NewCookies(true), logger)})
	if err != nil {
		t.Fatal(err)
	}
	return apitest.New(t, httpx.Chain(h, httpx.RequestID)), &logs
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	return v
}

func TestMeta(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build buildinfo.Info
		want  string
	}{
		{"stamped build", buildinfo.Info{Version: "v0.1.0", Commit: "abc1234", Date: "2026-12-20T10:00:00Z"},
			`{"builtAt":"2026-12-20T10:00:00Z","commit":"abc1234","signInMethods":[],"version":"v0.1.0"}`},
		{"go run", buildinfo.Info{Version: "dev"},
			`{"builtAt":null,"commit":"unknown","signInMethods":[],"version":"dev"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newClient(t, tc.build)
			rec := c.Get("/api/v1/meta")
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, want 200", rec.Code)
			}
			if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != tc.want {
				t.Errorf("body %s, want %s", got, tc.want)
			}
			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control %q, want no-store", cc)
			}
		})
	}
}

func TestMeIsUnauthenticated(t *testing.T) {
	c, _ := newClient(t, buildinfo.Info{})
	rec := c.Get("/api/v1/me")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rec.Code)
	}
	p := decode[httpx.Problem](t, rec)
	if p.RequestID == "" || p.RequestID != rec.Header().Get(httpx.RequestIDHeader) {
		t.Errorf("requestId %q, X-Request-Id %q", p.RequestID, rec.Header().Get(httpx.RequestIDHeader))
	}
	if p.Detail != "Not signed in." {
		t.Errorf("detail %q", p.Detail)
	}
}

// countingReader is a body of size bytes that counts how much of it the server reads.
type countingReader struct{ n, size int }

func (c *countingReader) Read(p []byte) (int, error) {
	if c.n >= c.size {
		return 0, io.EOF
	}
	k := min(len(p), c.size-c.n)
	c.n += k
	return k, nil
}

// The security check of the validator reads a body whole, even for operations that take none.
func TestBodiesOfBodilessOperationsAreNotRead(t *testing.T) {
	c, _ := newClient(t, buildinfo.Info{})
	body := &countingReader{size: 2 * MaxBody}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/me", body)
	rec := c.Do(req)
	if rec.Code != http.StatusUnauthorized || body.n != 0 {
		t.Errorf("status %d after reading %d bytes of the body; want 401 and nothing read", rec.Code, body.n)
	}
}

func TestRequestsTheSpecDoesntHave(t *testing.T) {
	c, _ := newClient(t, buildinfo.Info{})
	for _, tc := range []struct {
		method, target string
		status         int
		allow          string
	}{
		{http.MethodGet, "/api/v1/nope", http.StatusNotFound, ""},
		{http.MethodGet, "/api/v2/meta", http.StatusNotFound, ""},
		{http.MethodGet, "/api/", http.StatusNotFound, ""},
		{http.MethodPost, "/api/v1/meta", http.StatusMethodNotAllowed, "GET"},
		{http.MethodDelete, "/api/v1/me", http.StatusMethodNotAllowed, "GET"},
	} {
		rec := c.Do(httptest.NewRequestWithContext(t.Context(), tc.method, tc.target, nil))
		if rec.Code != tc.status || rec.Header().Get("Allow") != tc.allow {
			t.Errorf("%s %s: status %d, Allow %q; want %d, %q",
				tc.method, tc.target, rec.Code, rec.Header().Get("Allow"), tc.status, tc.allow)
		}
	}
}
