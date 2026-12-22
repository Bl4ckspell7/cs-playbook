package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

func newResetPasswordCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset-password <username>",
		Short: "Print a link that lets an account set a new password",
		Long: "Print a link that lets the account's owner set a new password, the last resort when they " +
			"lost both the password and their recovery codes. It works once, for 24 hours; a new link stops " +
			"the previous one. Using it signs the account out everywhere and replaces its recovery codes.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rt, closeRT, err := setup(cmd, "cs-playbook reset-password", true)
			if err != nil {
				return err
			}
			defer closeRT()
			ctx := cmd.Context()
			if err := migrate.RequireCurrent(ctx, rt.pool, rt.logger); err != nil {
				return err
			}
			svc, err := newIdentity(rt, nil)
			if err != nil {
				return err
			}
			username := args[0]
			link, expires, err := svc.CreatePasswordReset(ctx, username, nil)
			if err != nil {
				return err
			}
			// The log gets the fact, never the link: whoever holds it takes the account over.
			rt.logger.Info("password reset link issued", "username", username, "expires_at", expires)

			_, _ = fmt.Fprintf(cmd.OutOrStdout(),
				"Send this link to %s, privately: whoever opens it sets the account's password. It works once, until %s.\n\n  %s\n",
				username, expires.Local().Format("Mon 15:04 MST"), link)
			return nil
		},
	}
}
