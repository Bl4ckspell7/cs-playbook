// Package api serves the HTTP API that api/openapi.yaml describes: the generated strict server,
// request validation against the spec, and an RFC 9457 problem for every error.
package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	identity "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/httpapi"
	spaces "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/httpapi"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// BasePath is the spec's server URL: every operation's path is relative to it.
const BasePath = "/api/v1"

// Deps is what the handlers need.
type Deps struct {
	Logger   *slog.Logger
	Build    buildinfo.Info
	Identity *identity.Handlers
	Spaces   *spaces.Handlers
}

// Two embedded types can't share the name Handlers.
type (
	identityHandlers = identity.Handlers
	spacesHandlers   = spaces.Handlers
)

// Server implements every operation in the spec. Each module contributes a handler set by embedding,
// so an operation that no module implements, or that two do, fails the build.
type Server struct {
	metaHandlers
	*identityHandlers
	*spacesHandlers
}

var _ apigen.StrictServerInterface = (*Server)(nil)

// NewHandler returns the API, for the app's mux to mount at /api/.
func NewHandler(d Deps) (http.Handler, error) {
	spec, err := apigen.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("api: load the embedded spec: %w", err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		return nil, fmt.Errorf("api: route the spec: %w", err)
	}
	errs := errorWriter{logger: d.Logger, router: router}

	srv := &Server{
		metaHandlers:     metaHandlers{build: d.Build, signInMethods: d.Identity.Methods()},
		identityHandlers: d.Identity,
		spacesHandlers:   d.Spaces,
	}
	strict := apigen.NewStrictHandlerWithOptions(srv, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  errs.unreadable,
		ResponseErrorHandlerFunc: errs.handlerFailed,
	})
	operations := apigen.HandlerWithOptions(strict, apigen.StdHTTPServerOptions{
		BaseURL:          BasePath,
		BaseRouter:       http.NewServeMux(),
		ErrorHandlerFunc: errs.unreadable,
	})
	validate := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options:               openapi3filter.Options{AuthenticationFunc: authenticate},
		ErrorHandlerWithOpts:  errs.rejected,
		SilenceServersWarning: true, // the server URL is a path; any host matches
	})
	return httpx.Chain(operations, noStore, limitBodies(router), d.Identity.Authenticate, validate), nil
}

// errNotSignedIn fails an operation's security requirement; the validator answers it with a 401.
var errNotSignedIn = errors.New("not signed in")

// authenticate checks an operation's security scheme against what the identity middleware found:
// a session's actor, or a sign-in in progress.
func authenticate(_ context.Context, in *openapi3filter.AuthenticationInput) error {
	ctx := in.RequestValidationInput.Request.Context()
	switch in.SecuritySchemeName {
	case "sessionCookie":
		if actor.From(ctx).SignedIn() {
			return nil
		}
	case "signInCookie":
		if identity.HasSignIn(ctx) {
			return nil
		}
	default:
		return fmt.Errorf("security scheme %q has no check", in.SecuritySchemeName)
	}
	return errNotSignedIn
}

// MaxBody caps a request body: the validator reads a body whole, so an uncapped one would be read
// into memory at any size.
const MaxBody = 1 << 20

// limitBodies drops the body of an operation that takes none, which the validator's security check
// would read all the same, and caps the others at MaxBody.
func limitBodies(router routers.Router) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if route, _, err := router.FindRoute(r); err == nil && route.Operation.RequestBody == nil {
				r.Body, r.ContentLength = http.NoBody, 0
			} else {
				r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// noStore keeps API responses out of shared and browser caches: they can be personal.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}
