package cli

import (
	"bytes"
	"os"
	"regexp"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

func TestResetPassword(t *testing.T) {
	pool := pgtest.New(t)
	t.Setenv("CSP_DATABASE_URL", pool.Config().ConnString())
	t.Setenv("CSP_PUBLIC_URL", "https://cs.example.org")
	t.Setenv("CSP_LOG_LEVEL", "error")
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO identity.account (username, display_name) VALUES ('Alice', 'Alice')`); err != nil {
		t.Fatal(err)
	}

	run := func(username string) (string, error) {
		cmd := newResetPasswordCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{username})
		err := cmd.ExecuteContext(t.Context())
		return out.String(), err
	}

	out, err := run("alice")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\n  https://cs\.example\.org/reset#[A-Za-z0-9_-]{22}\n$`).MatchString(out) {
		t.Errorf("output %q has no reset link", out)
	}
	if _, err := run("nobody"); err == nil || err.Error() != `There is no account "nobody".` {
		t.Errorf("unknown username: %v", err)
	}
}
