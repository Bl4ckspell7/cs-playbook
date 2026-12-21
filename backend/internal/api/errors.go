package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// statusOf maps the failures use cases expect to HTTP.
var statusOf = map[apperr.Kind]int{
	apperr.Invalid:         http.StatusBadRequest,
	apperr.Unauthenticated: http.StatusUnauthorized,
	apperr.Forbidden:       http.StatusForbidden,
	apperr.NotFound:        http.StatusNotFound,
	apperr.Conflict:        http.StatusConflict,
	apperr.Gone:            http.StatusGone,
	apperr.TooMany:         http.StatusTooManyRequests,
}

// methods are the ones an Allow header can list.
var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

// errorWriter answers every API error with a problem.
type errorWriter struct {
	logger *slog.Logger
	router routers.Router
}

// handlerFailed answers an error a handler returned: an expected failure with its status and detail,
// anything else with a 500 whose cause only the log sees.
func (e errorWriter) handlerFailed(w http.ResponseWriter, r *http.Request, err error) {
	if ae := apperr.As(err); ae != nil {
		if status, ok := statusOf[ae.Kind]; ok {
			if ae.Kind == apperr.TooMany {
				w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(ae.RetryAfter.Seconds())))))
			}
			httpx.WriteCodedProblem(w, r, status, ae.Code, ae.Detail)
			return
		}
	}
	e.internal(w, r, err)
}

// unreadable answers a request the generated code could not decode. The validator runs first, so
// this only catches what the spec can't describe.
func (e errorWriter) unreadable(w http.ResponseWriter, r *http.Request, err error) {
	if tooLarge(err) {
		httpx.WriteProblem(w, r, http.StatusRequestEntityTooLarge, tooLargeDetail)
		return
	}
	httpx.WriteProblem(w, r, http.StatusBadRequest, "The request could not be read.")
}

var tooLargeDetail = fmt.Sprintf("The request body is over the limit of %d KiB.", MaxBody/1024)

// tooLarge reports whether err comes from a body that hit the MaxBody cap.
func tooLarge(err error) bool {
	var mbe *http.MaxBytesError
	return errors.As(err, &mbe)
}

// rejected answers a request that doesn't match the spec. The validator reports a wrong method as a
// missing route, so the router is asked again for the methods the path does have.
func (e errorWriter) rejected(_ context.Context, err error, w http.ResponseWriter, r *http.Request,
	opts nethttpmiddleware.ErrorHandlerOpts,
) {
	switch {
	case errors.Is(err, routers.ErrMethodNotAllowed):
		w.Header().Set("Allow", strings.Join(e.allowed(r), ", "))
		httpx.WriteProblem(w, r, http.StatusMethodNotAllowed, "")
	case tooLarge(err):
		httpx.WriteProblem(w, r, http.StatusRequestEntityTooLarge, tooLargeDetail)
	case opts.StatusCode == http.StatusUnauthorized:
		httpx.WriteProblem(w, r, http.StatusUnauthorized, "Not signed in.")
	case opts.StatusCode == http.StatusBadRequest:
		httpx.WriteProblem(w, r, http.StatusBadRequest, requestErrorDetail(err))
	case opts.StatusCode >= http.StatusInternalServerError:
		e.internal(w, r, err)
	default:
		httpx.WriteProblem(w, r, opts.StatusCode, "")
	}
}

func (e errorWriter) internal(w http.ResponseWriter, r *http.Request, err error) {
	e.logger.ErrorContext(r.Context(), "api request failed", "err", err, "method", r.Method,
		"path", r.URL.Path, "request_id", httpx.RequestIDFrom(r.Context()))
	httpx.WriteProblem(w, r, http.StatusInternalServerError, "")
}

// allowed returns the methods the spec has for r's path.
func (e errorWriter) allowed(r *http.Request) []string {
	var allow []string
	for _, m := range methods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, _, err := e.router.FindRoute(probe); err == nil {
			allow = append(allow, m)
		}
	}
	return allow
}

// requestErrorDetail says which part of the request broke the spec, without the schema dump that
// kin-openapi puts into its messages.
func requestErrorDetail(err error) string {
	var re *openapi3filter.RequestError
	if !errors.As(err, &re) {
		return "The request does not match the API description."
	}
	reason := re.Reason
	var se *openapi3.SchemaError
	switch {
	case errors.As(re.Err, &se):
		reason = schemaReason(se)
	case re.Err != nil && reason == "":
		reason = re.Err.Error()
	}
	switch {
	case re.Parameter != nil:
		return fmt.Sprintf("Parameter %q in %s: %s", re.Parameter.Name, re.Parameter.In, reason)
	case re.RequestBody != nil:
		return "Request body: " + reason
	default:
		return reason
	}
}

// finding is one line of a JSON Schema 2020-12 validation message: - at '/name': maxLength: got 12, want 5
var finding = regexp.MustCompile(`^- at '([^']*)': (.+)$`)

// schemaReason lists the findings of a schema error as "/name: maxLength: got 12, want 5", without
// the header line that names the validator's placeholder schema URL.
func schemaReason(se *openapi3.SchemaError) string {
	var found []string
	for line := range strings.SplitSeq(se.Reason, "\n") {
		m := finding.FindStringSubmatch(strings.TrimSpace(line))
		switch {
		case m == nil:
		case m[1] == "":
			found = append(found, m[2])
		default:
			found = append(found, m[1]+": "+m[2])
		}
	}
	if len(found) > 0 {
		return strings.Join(found, "; ")
	}
	if ptr := se.JSONPointer(); len(ptr) > 0 {
		return "/" + strings.Join(ptr, "/") + ": " + se.Reason
	}
	return se.Reason
}
