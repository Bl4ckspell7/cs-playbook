package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

func newServeCmd(build buildinfo.Info) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the web server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			rt, closeRT, err := setup(cmd, "cs-playbook serve")
			if err != nil {
				return err
			}
			err = serve(cmd.Context(), rt, build)
			if errors.Is(err, httpx.ErrShutdownTimeout) {
				// Requests that ignore cancellation still hold connections, and closing the pool would
				// wait for them; exit instead.
				return err
			}
			closeRT()
			return err
		},
	}
}

func serve(ctx context.Context, rt *runtime, build buildinfo.Info) error {
	if err := migrate.RequireCurrent(ctx, rt.pool, rt.logger); err != nil {
		return err
	}

	apiHandler, err := api.NewHandler(api.Deps{Logger: rt.logger, Build: build})
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	httpx.RegisterHealth(mux, rt.pool, rt.logger)
	mux.Handle("/api/", apiHandler)
	handler := httpx.Chain(mux, httpx.RequestID, httpx.AccessLog(rt.logger), httpx.Recover(rt.logger))

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", rt.cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", rt.cfg.HTTPAddr, err)
	}
	return httpx.Serve(ctx, ln, handler, rt.logger)
}
