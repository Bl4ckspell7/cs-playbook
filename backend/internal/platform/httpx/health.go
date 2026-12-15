package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Pinger is the part of the database pool that readiness needs.
type Pinger interface {
	Ping(ctx context.Context) error
}

// RegisterHealth adds /healthz (the process answers) and /readyz (it can also reach the database).
func RegisterHealth(mux *http.ServeMux, db Pinger, logger *slog.Logger) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writePlain(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			logger.WarnContext(r.Context(), "readiness check failed", "err", err)
			writePlain(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writePlain(w, http.StatusOK, "ok")
	})
}

func writePlain(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body + "\n"))
}
