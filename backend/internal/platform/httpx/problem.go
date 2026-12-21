package httpx

import (
	"encoding/json"
	"net/http"
)

// ProblemContentType is the media type of RFC 9457 problem details.
const ProblemContentType = "application/problem+json"

// Problem is an RFC 9457 problem detail, the body of every error response. It matches the Problem
// schema in api/openapi.yaml; the API's contract tests check that.
type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
	// Code names the rule that failed, for clients that word the message themselves.
	Code      string `json:"code,omitempty"`
	RequestID string `json:"requestId"`
}

// WriteProblem answers with a problem for status. detail is shown to the user, so it must not carry
// internals; empty leaves it out. The request id lets a user's report be matched to the log.
func WriteProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	WriteCodedProblem(w, r, status, "", detail)
}

// WriteCodedProblem is WriteProblem with a code that names the rule that failed; empty leaves it out.
func WriteCodedProblem(w http.ResponseWriter, r *http.Request, status int, code, detail string) {
	h := w.Header()
	h.Del("Content-Length") // a handler that set one and then failed would cut the problem short
	h.Set("Content-Type", ProblemContentType)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{
		Type:      "about:blank",
		Title:     http.StatusText(status),
		Status:    status,
		Detail:    detail,
		Code:      code,
		RequestID: RequestIDFrom(r.Context()),
	})
}
