package httpx

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"time"
)

// Middleware wraps a handler.
type Middleware func(http.Handler) http.Handler

// Chain applies middleware so that the first one listed runs first.
func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}

// SecurityHeaders sets the headers every response needs, whichever handler answers. The web app's
// page adds its content security policy. hsts is for an app served over HTTPS: browsers then never
// try plain HTTP for a year. It leaves out includeSubDomains, as other sites may share the domain.
func SecurityHeaders(hsts bool) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// CrossOrigin rejects a POST, PUT, PATCH or DELETE that a browser sends from another site, so no other
// site can act with a visitor's session cookie. Go's CrossOriginProtection reads Sec-Fetch-Site and
// falls back to comparing Origin with Host; requests without either, from tools rather than
// browsers, carry no visitor's cookie and pass.
func CrossOrigin(next http.Handler) http.Handler {
	p := http.NewCrossOriginProtection()
	p.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteProblem(w, r, http.StatusForbidden, "Requests from other sites are not allowed.")
	}))
	return p.Handler(next)
}

// RequestIDHeader carries the request id in the response.
const RequestIDHeader = "X-Request-Id"

type requestIDKey struct{}

// RequestID gives every request a fresh id and echoes it in the response, so a user's error report can
// be matched to the log. A client-sent id is ignored: anyone could reuse someone else's.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := newRequestID()
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

// RequestIDFrom returns the request id that RequestID stored, or "".
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	return hex.EncodeToString(b)
}

// Recover turns a panic into a logged 500 instead of a dropped connection. If the response had already
// started, it aborts the connection instead, so the client can't take half a response for a whole one.
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := wrap(w)
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				// net/http's way to abort a response on purpose; let it do its job.
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v)
				}
				logger.ErrorContext(r.Context(), "panic in handler",
					"panic", v, "request_id", RequestIDFrom(r.Context()), "stack", string(debug.Stack()))
				if rec.wroteHeader {
					panic(http.ErrAbortHandler)
				}
				WriteProblem(rec, r, http.StatusInternalServerError, "")
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// AccessLog logs one line per request. A request aborted by a panic (http.ErrAbortHandler, which
// Recover also uses for half-written responses) is logged with aborted=true, as its status never
// reached the client. The query string is left out: it can carry tokens.
func AccessLog(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := wrap(w)
			defer func() {
				v := recover()
				level := slog.LevelInfo
				if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
					level = slog.LevelDebug // probes would drown everything else
				}
				logger.Log(r.Context(), level, "http request",
					"method", r.Method,
					"path", r.URL.Path,
					"status", rec.status(),
					"aborted", v != nil,
					"bytes", rec.bytes,
					"duration_ms", time.Since(start).Milliseconds(),
					"request_id", RequestIDFrom(r.Context()),
				)
				if v != nil {
					panic(v)
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// recorder remembers the final status and size of a response. Flush and Hijack pass through for code
// that type-asserts them; Unwrap does the same for http.ResponseController.
type recorder struct {
	http.ResponseWriter
	code        int
	wroteHeader bool
	bytes       int64
}

func wrap(w http.ResponseWriter) *recorder {
	if rec, ok := w.(*recorder); ok {
		return rec
	}
	return &recorder{ResponseWriter: w}
}

func (r *recorder) WriteHeader(code int) {
	// 1xx responses (103 Early Hints) come before the real one.
	if !r.wroteHeader && code >= 200 {
		r.code, r.wroteHeader = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += int64(n)
	return n, err
}

func (r *recorder) Flush() {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	_ = http.NewResponseController(r.ResponseWriter).Flush()
}

func (r *recorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(r.ResponseWriter).Hijack()
	if err == nil && !r.wroteHeader {
		r.code, r.wroteHeader = http.StatusSwitchingProtocols, true // the handler now owns the connection
	}
	return conn, rw, err
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *recorder) status() int {
	if !r.wroteHeader {
		return http.StatusOK
	}
	return r.code
}
