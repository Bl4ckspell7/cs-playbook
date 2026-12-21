package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestHealth(t *testing.T) {
	tests := []struct {
		path string
		db   error
		want int
	}{
		{"/healthz", nil, http.StatusOK},
		{"/healthz", errors.New("down"), http.StatusOK}, // liveness doesn't depend on the database
		{"/readyz", nil, http.StatusOK},
		{"/readyz", errors.New("down"), http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		mux := http.NewServeMux()
		RegisterHealth(mux, fakeDB{tt.db}, discard())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))
		if rec.Code != tt.want {
			t.Errorf("%s with db error %v: status %d, want %d", tt.path, tt.db, rec.Code, tt.want)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q", tt.path, got)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	for _, hsts := range []bool{false, true} {
		rec := httptest.NewRecorder()
		SecurityHeaders(hsts)(http.NotFoundHandler()).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
		want := map[string]string{
			"X-Content-Type-Options":    "nosniff",
			"Referrer-Policy":           "strict-origin-when-cross-origin",
			"Strict-Transport-Security": "",
		}
		if hsts {
			want["Strict-Transport-Security"] = "max-age=31536000"
		}
		for header, w := range want {
			if got := rec.Header().Get(header); got != w {
				t.Errorf("hsts %v: %s: %q, want %q", hsts, header, got, w)
			}
		}
	}
}

func TestCrossOrigin(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := CrossOrigin(ok)
	tests := []struct {
		name, method string
		header       map[string]string
		want         int
	}{
		{"same-site POST", http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusNoContent},
		{"cross-site POST", http.MethodPost, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"cross-site DELETE by Origin alone", http.MethodDelete,
			map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		{"same Origin and Host", http.MethodPost, map[string]string{"Origin": "http://example.com"}, http.StatusNoContent},
		{"cross-site GET", http.MethodGet, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusNoContent},
		{"a tool without either header", http.MethodPost, nil, http.StatusNoContent},
	}
	for _, tt := range tests {
		req := httptest.NewRequestWithContext(t.Context(), tt.method, "http://example.com/api/v1/x", nil)
		for k, v := range tt.header {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tt.want {
			t.Errorf("%s: status %d, want %d", tt.name, rec.Code, tt.want)
		}
		if rec.Code == http.StatusForbidden && rec.Header().Get("Content-Type") != ProblemContentType {
			t.Errorf("%s: Content-Type %q, want a problem", tt.name, rec.Header().Get("Content-Type"))
		}
	}
}

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = RequestIDFrom(r.Context())
	}))

	ids := map[string]bool{}
	for range 3 {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set(RequestIDHeader, "someone-elses-id") // must be ignored
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		echoed := rec.Header().Get(RequestIDHeader)
		if echoed != seen || len(seen) != 32 || seen == "someone-elses-id" {
			t.Errorf("handler saw %q, response says %q", seen, echoed)
		}
		ids[seen] = true
	}
	if len(ids) != 3 {
		t.Errorf("ids repeat: %v", ids)
	}
}

func TestRecoverAbortsAStartedResponse(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("half a "))
		panic("kaboom")
	}), RequestID, AccessLog(logger), Recover(logger))

	defer func() {
		if err, _ := recover().(error); !errors.Is(err, http.ErrAbortHandler) {
			t.Fatalf("recovered %v, want http.ErrAbortHandler so net/http drops the connection", err)
		}
		if !strings.Contains(logs.String(), "panic in handler") || !strings.Contains(logs.String(), `"aborted":true`) {
			t.Errorf("want the panic and an aborted access line logged: %s", logs.String())
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
}

func TestRecorderPassThrough(t *testing.T) {
	rec := wrap(httptest.NewRecorder())
	rec.WriteHeader(http.StatusEarlyHints)
	if rec.wroteHeader {
		t.Error("a 1xx response was taken for the final status")
	}
	rec.WriteHeader(http.StatusCreated)
	if rec.status() != http.StatusCreated {
		t.Errorf("status %d, want 201", rec.status())
	}
	var w http.ResponseWriter = rec
	if _, ok := w.(http.Flusher); !ok {
		t.Error("recorder hides http.Flusher")
	}
}

func TestRecoverAndAccessLog(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("kaboom") })
	mux.HandleFunc("GET /teapot", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("short and stout"))
	})
	h := Chain(mux, RequestID, AccessLog(logger), Recover(logger))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom?token=secret", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic gave status %d, want 500", rec.Code)
	}
	if p := decodeProblem(t, rec); p.Status != 500 || p.RequestID != rec.Header().Get(RequestIDHeader) || p.Detail != "" {
		t.Errorf("panic answered %+v, want a 500 problem with the request id and no detail", p)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/teapot", nil))

	var lines []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(logs.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		lines = append(lines, m)
	}
	if len(lines) != 3 {
		t.Fatalf("got %d log lines, want 3 (panic, 2 requests): %s", len(lines), logs.String())
	}
	if lines[0]["msg"] != "panic in handler" || lines[0]["request_id"] == "" {
		t.Errorf("panic line: %v", lines[0])
	}
	if lines[1]["status"] != float64(500) || lines[1]["path"] != "/boom" {
		t.Errorf("first access line: %v", lines[1])
	}
	if lines[2]["status"] != float64(418) || lines[2]["bytes"] != float64(len("short and stout")) {
		t.Errorf("second access line: %v", lines[2])
	}
	if strings.Contains(logs.String(), "secret") {
		t.Errorf("the query string reached the log: %s", logs.String())
	}
}

func TestServeCancelsRequestsThatOutliveTheShutdown(t *testing.T) {
	shutdownTimeout = 100 * time.Millisecond
	t.Cleanup(func() { shutdownTimeout = ShutdownTimeout })

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, cancelled := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, ln, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			close(started)
			<-r.Context().Done() // a slow request that at least honours cancellation
			close(cancelled)
		}), discard())
	}()

	go func() {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+ln.Addr().String(), nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, ErrShutdownTimeout) {
			t.Fatalf("Serve returned %v, want ErrShutdownTimeout", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return")
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the running request's context was never cancelled")
	}
}

func TestServeShutsDownOnCancel(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("hi"))
		}), discard())
	}()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve returned %v, want nil after cancel", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after cancel")
	}
}
