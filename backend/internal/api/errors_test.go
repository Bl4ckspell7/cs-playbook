package api

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

func TestHandlerFailures(t *testing.T) {
	var logs bytes.Buffer
	e := errorWriter{logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	serve := func(err error) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			e.handlerFailed(w, r, err)
		}))
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/x", nil))
		return rec
	}

	for kind, status := range statusOf {
		rec := serve(fmt.Errorf("load lineup: %w", apperr.New(kind, "Some detail.")))
		if p := decode[httpx.Problem](t, rec); rec.Code != status || p.Status != status || p.Detail != "Some detail." {
			t.Errorf("kind %d: status %d, problem %+v; want %d with the detail", kind, rec.Code, p, status)
		}
	}
	if logs.Len() != 0 {
		t.Errorf("expected failures were logged: %s", logs.String())
	}

	rec := serve(errors.New("dial tcp 10.0.0.5:5432: password=hunter2"))
	p := decode[httpx.Problem](t, rec)
	if rec.Code != http.StatusInternalServerError || p.Detail != "" || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("internal error answered %d %s; want a 500 without the cause", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "hunter2") || !strings.Contains(logs.String(), p.RequestID) {
		t.Errorf("the cause and the request id should be logged: %s", logs.String())
	}
}

// A spec with what the real one doesn't have yet: a parameter and a request body.
const validationSpec = `
openapi: 3.1.1
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /things:
    post:
      parameters:
        - {name: limit, in: query, schema: {type: integer, maximum: 50}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties:
                name: {type: string, maxLength: 5}
                note: {type: [string, "null"]}
      responses:
        "204": {description: Created.}
`

func TestRejectedRequestsSayWhatIsWrong(t *testing.T) {
	spec, err := openapi3.NewLoader().LoadFromData([]byte(validationSpec))
	if err != nil {
		t.Fatal(err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatal(err)
	}
	e := errorWriter{logger: slog.New(slog.NewTextHandler(io.Discard, nil)), router: router}
	h := httpx.Chain(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
		limitBodies(router),
		nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
			ErrorHandlerWithOpts: e.rejected, SilenceServersWarning: true,
		}),
	)

	// The details pin kin-openapi's message format: a change there shows up here.
	for _, tc := range []struct {
		query, body string
		status      int
		detail      string
	}{
		{"", `{"name":"ok","note":null}`, http.StatusNoContent, ""},
		{"?limit=abc", `{"name":"ok"}`, http.StatusBadRequest,
			`Parameter "limit" in query: value abc: an invalid integer: invalid syntax`},
		{"?limit=99", `{"name":"ok"}`, http.StatusBadRequest, `Parameter "limit" in query: maximum: got 99, want 50`},
		{"", `{"name":"far too long"}`, http.StatusBadRequest, "Request body: /name: maxLength: got 12, want 5"},
		{"", `{"note":"x"}`, http.StatusBadRequest, "Request body: missing property 'name'"},
		{"", `{"name":`, http.StatusBadRequest, "Request body: failed to decode request body"},
		{"", `{"name":"` + strings.Repeat("a", MaxBody) + `"}`, http.StatusRequestEntityTooLarge, tooLargeDetail},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/things"+tc.query,
			strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := tc.body[:min(len(tc.body), 40)]
		if rec.Code != tc.status {
			t.Errorf("%s %s: status %d, want %d: %s", tc.query, body, rec.Code, tc.status, rec.Body)
			continue
		}
		if tc.status == http.StatusNoContent {
			continue
		}
		if p := decode[httpx.Problem](t, rec); p.Detail != tc.detail {
			t.Errorf("%s %s: detail %q, want %q", tc.query, body, p.Detail, tc.detail)
		}
	}
}
