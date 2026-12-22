package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"

	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/httpapi"
	spaceshttp "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/httpapi"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/webui"
	"github.com/Bl4ckspell7/cs-playbook/web"
)

func newServeCmd(build buildinfo.Info) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the web server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			rt, closeRT, err := setup(cmd, "cs-playbook serve", true)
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

	si, err := newSignIn(rt.cfg, build.Version)
	if err != nil {
		return err
	}
	svc, err := newIdentity(rt, si.providers)
	if err != nil {
		return err
	}
	warnAboutSignIn(rt, svc.Methods())
	secure := rt.cfg.PublicURL.Secure()
	identity := httpapi.New(svc, httpapi.NewCookies(secure), rt.logger)
	spaces, err := newSpaces(rt, svc)
	if err != nil {
		return err
	}
	apiHandler, err := api.NewHandler(api.Deps{
		Logger: rt.logger, Build: build, Identity: identity, Spaces: spaceshttp.New(spaces),
	})
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	httpx.RegisterHealth(mux, rt.pool, rt.logger)
	mux.Handle("/api/", apiHandler)
	mux.HandleFunc(httpapi.CallbackPattern, identity.Callback)
	if si.mount != nil {
		si.mount(mux)
	}
	if files, ok := web.Files(); ok {
		ui, err := webui.New(files)
		if err != nil {
			return err
		}
		mux.Handle("/", ui)
	}
	handler := httpx.Chain(mux, httpx.RequestID, httpx.ClientIP(rt.cfg.TrustedProxies), httpx.SecurityHeaders(secure),
		httpx.AccessLog(rt.logger), httpx.Recover(rt.logger), httpx.CrossOrigin)

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", rt.cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", rt.cfg.HTTPAddr, err)
	}
	return httpx.Serve(ctx, ln, handler, rt.logger)
}

// warnAboutSignIn logs the sign-in setups that are only right for development.
func warnAboutSignIn(rt *runtime, methods []string) {
	if slices.Contains(methods, "dev") {
		rt.logger.Warn("the dev sign-in is on: anyone can sign in as anyone; never run this build in production")
	}
	if rt.cfg.DevFakeProviders {
		rt.logger.Warn("CSP_DEV_FAKE_PROVIDERS is on: Steam and Discord sign-in go to fakes that vouch for anyone")
	}
	if !rt.cfg.PublicURL.Secure() {
		rt.logger.Warn("CSP_PUBLIC_URL is plain http: the session cookie is not Secure; for development only",
			"public_url", rt.cfg.PublicURL.String())
	}
}
