// Command cs-playbook runs the cs-playbook web app: the HTTP server, the job worker and the schema
// migrations, all from one binary.
package main

import (
	"os"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/cli"
)

// Stamped at build time with -ldflags; an unstamped build reads what it can from the VCS build info.
var (
	version = "dev"
	commit  = ""
	date    = ""
)

func main() {
	os.Exit(cli.Execute(version, commit, date))
}
