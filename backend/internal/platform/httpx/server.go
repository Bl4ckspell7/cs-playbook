// Package httpx holds the HTTP plumbing every route shares: the server, the middleware and the health
// endpoints.
package httpx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// ShutdownTimeout bounds how long in-flight requests get to finish after a stop signal; after it their
// contexts are cancelled and their connections closed.
const ShutdownTimeout = 15 * time.Second

// ErrShutdownTimeout means requests were still running when ShutdownTimeout ran out. They may still
// hold database connections, so the caller should exit rather than wait for them.
var ErrShutdownTimeout = errors.New("http server: requests still running after the shutdown timeout")

var shutdownTimeout = ShutdownTimeout // tests shorten it

// Serve runs handler on ln until ctx is cancelled, then shuts down gracefully.
func Serve(ctx context.Context, ln net.Listener, handler http.Handler, logger *slog.Logger) error {
	// Request contexts outlive the stop signal, so in-flight requests can finish; hardStop ends them.
	base, hardStop := context.WithCancel(context.WithoutCancel(ctx))
	defer hardStop()
	srv := &http.Server{
		Handler: handler,
		// Slow-header clients can't hold connections open. Bodies get per-route limits instead of a
		// global read timeout, because uploads and WebSockets need long-running requests.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		BaseContext:       func(net.Listener) context.Context { return base },
	}

	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	logger.Info("http server listening", "addr", ln.Addr().String())

	select {
	case err := <-served:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	logger.Info("http server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Requests still running: cancel them so they release their database connections.
		hardStop()
		return errors.Join(ErrShutdownTimeout, err, srv.Close())
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}
