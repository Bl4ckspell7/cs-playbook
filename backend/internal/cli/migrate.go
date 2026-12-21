package cli

import (
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Manage the database schema",
		Args:  cobra.NoArgs,
		// Without a run function cobra shows help and exits 0, even for a mistyped subcommand.
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "up",
			Short: "Apply every pending migration",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				rt, closeRT, err := setup(cmd, "cs-playbook migrate", false)
				if err != nil {
					return err
				}
				defer closeRT()
				if err := migrate.Up(cmd.Context(), rt.pool, rt.logger); err != nil {
					return err
				}
				rt.logger.Info("database schema is current")
				return nil
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "Show which migrations are applied",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				rt, closeRT, err := setup(cmd, "cs-playbook migrate", false)
				if err != nil {
					return err
				}
				defer closeRT()
				statuses, err := migrate.Status(cmd.Context(), rt.pool)
				if err != nil {
					return err
				}
				// goose stores the time without a zone, in the database's time zone, so it is printed as is.
				tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
				_, _ = fmt.Fprintln(tw, "VERSION\tSTATE\tAPPLIED (DATABASE TIME)\tFILE")
				pending := false
				for _, s := range statuses {
					applied := "-"
					if !s.AppliedAt.IsZero() {
						applied = s.AppliedAt.Format(time.DateTime)
					}
					pending = pending || s.State != goose.StateApplied
					_, _ = fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", s.Source.Version, s.State, applied, s.Source.Path)
				}
				if err := tw.Flush(); err != nil {
					return err
				}
				if pending {
					return nil // River's schema can't be checked before the app's own migrations ran
				}
				river, err := jobs.Pending(cmd.Context(), rt.pool, rt.logger)
				if err != nil {
					return err
				}
				if len(river) == 0 {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "River: current")
				}
				for _, m := range river {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "River: "+m)
				}
				return nil
			},
		},
	)
	return cmd
}
