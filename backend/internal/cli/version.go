package cli

import (
	"fmt"
	goruntime "runtime"
	"runtime/debug"

	"github.com/spf13/cobra"
)

func newVersionCmd(version, commit, date string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), versionLine(version, commit, date))
		},
	}
}

// versionLine fills in the commit from the VCS build info when ldflags didn't set it. Without a build
// date it shows the commit time instead, labelled as such.
func versionLine(version, commit, date string) string {
	when := "built " + date
	if info, ok := debug.ReadBuildInfo(); ok {
		modified := false
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				if commit == "" {
					commit = s.Value
				}
			case "vcs.time":
				if date == "" {
					when = "committed " + s.Value
				}
			case "vcs.modified":
				modified = s.Value == "true"
			}
		}
		if modified && commit != "" {
			commit += "-dirty"
		}
	}
	if commit == "" {
		commit = "unknown"
	}
	if when == "built " {
		when = "build date unknown"
	}
	return fmt.Sprintf("cs-playbook %s (commit %s, %s, %s)", version, commit, when, goruntime.Version())
}
