// Package apitest sends requests to an API handler and checks every response against
// api/openapi.yaml, so a handler can't drift from the contract the web client is generated from.
package apitest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
)

// Client serves requests with a handler and validates the responses.
type Client struct {
	t       testing.TB
	handler http.Handler
	spec    *openapi3.T
	router  routers.Router
}

// New returns a Client for handler, which serves the API under its spec's paths.
func New(t testing.TB, handler http.Handler) *Client {
	t.Helper()
	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatalf("load the spec: %v", err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatalf("route the spec: %v", err)
	}
	return &Client{t: t, handler: handler, spec: spec, router: router}
}

// Get serves a GET of target.
func (c *Client) Get(target string) *httptest.ResponseRecorder {
	c.t.Helper()
	return c.Do(httptest.NewRequestWithContext(c.t.Context(), http.MethodGet, target, nil))
}

// Do serves req and fails the test when the response breaks the spec. A request the spec has no
// operation for must still get a problem.
func (c *Client) Do(req *http.Request) *httptest.ResponseRecorder {
	c.t.Helper()
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)

	route, params, err := c.router.FindRoute(req)
	if err != nil {
		c.checkProblem(req, rec)
		return rec
	}
	opts := &openapi3filter.Options{IncludeResponseStatus: true}
	err = openapi3filter.ValidateResponse(req.Context(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request: req, PathParams: params, Route: route, Options: opts,
		},
		Status:  rec.Code,
		Header:  rec.Header(),
		Body:    io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		Options: opts,
	})
	if err != nil {
		c.t.Errorf("%s %s: the response breaks the spec: %v\nbody: %s", req.Method, req.URL, err, rec.Body)
	}
	return rec
}

func (c *Client) checkProblem(req *http.Request, rec *httptest.ResponseRecorder) {
	c.t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		c.t.Errorf("%s %s: Content-Type %q, want application/problem+json", req.Method, req.URL, ct)
		return
	}
	var body any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		c.t.Errorf("%s %s: problem body %q: %v", req.Method, req.URL, rec.Body, err)
		return
	}
	schema := c.spec.Components.Schemas["Problem"].Value
	if err := c.spec.ValidateSchemaJSON(schema, body, openapi3.EnableJSONSchema2020()); err != nil {
		c.t.Errorf("%s %s: the problem breaks the spec: %v\nbody: %s", req.Method, req.URL, err, rec.Body)
	}
}
