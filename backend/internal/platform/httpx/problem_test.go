package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// decodeProblem checks the problem headers of rec and returns its body.
func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) Problem {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != ProblemContentType {
		t.Errorf("Content-Type %q, want %q", ct, ProblemContentType)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", cc)
	}
	var p Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("problem body %q: %v", rec.Body.String(), err)
	}
	return p
}

func TestWriteProblem(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "5") // left by a handler that failed afterwards
		WriteProblem(w, r, http.StatusNotFound, "No such lineup.")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", rec.Code)
	}
	if cl := rec.Header().Get("Content-Length"); cl != "" {
		t.Errorf("Content-Length %q stayed; the problem would be cut short", cl)
	}
	want := Problem{
		Type: "about:blank", Title: "Not Found", Status: 404, Detail: "No such lineup.",
		RequestID: rec.Header().Get(RequestIDHeader),
	}
	if got := decodeProblem(t, rec); got != want || got.RequestID == "" {
		t.Errorf("problem %+v, want %+v", got, want)
	}
}

func TestWriteCodedProblem(t *testing.T) {
	rec := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
	WriteCodedProblem(rec, r, http.StatusBadRequest, "password-short", "Use at least 12 characters.")
	want := Problem{
		Type: "about:blank", Title: "Bad Request", Status: 400, Detail: "Use at least 12 characters.",
		Code: "password-short",
	}
	if got := decodeProblem(t, rec); got != want {
		t.Errorf("problem %+v, want %+v", got, want)
	}
}
