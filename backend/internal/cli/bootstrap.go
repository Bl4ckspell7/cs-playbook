package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

func newBootstrapCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Print a link that creates the first admin account",
		Long: "Print a link that creates the first admin account. It works once, for one hour; a new link " +
			"stops the previous one. Once the instance has an admin, admins invite people in the app.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			rt, closeRT, err := setup(cmd, "cs-playbook bootstrap", true)
			if err != nil {
				return err
			}
			defer closeRT()
			ctx := cmd.Context()
			if err := migrate.RequireCurrent(ctx, rt.pool, rt.logger); err != nil {
				return err
			}
			svc, err := newIdentity(rt)
			if err != nil {
				return err
			}
			link, expires, err := svc.Bootstrap(ctx, force)
			if err != nil {
				return err
			}
			// The log gets the fact, never the link: whoever holds it becomes an admin.
			rt.logger.Info("bootstrap link issued", "expires_at", expires, "force", force)

			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "Open this link to create the first admin account. It works once, until %s.\n\n  %s\n",
				expires.Local().Format("15:04 MST"), link)
			if len(svc.Methods()) == 0 {
				_, _ = fmt.Fprintln(out, "\nThis build has no sign-in method yet, so the link can't be used.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false,
		"issue a link even though an admin exists, for an instance whose admins are locked out")
	return cmd
}
