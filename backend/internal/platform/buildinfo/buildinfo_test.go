package buildinfo

import (
	"runtime/debug"
	"testing"
	"time"
)

func vcs(revision, commitTime string, modified bool) *debug.BuildInfo {
	m := "false"
	if modified {
		m = "true"
	}
	return &debug.BuildInfo{Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: revision},
		{Key: "vcs.time", Value: commitTime},
		{Key: "vcs.modified", Value: m},
	}}
}

func TestResolve(t *testing.T) {
	for _, tc := range []struct {
		name                string
		version, commit     string
		date                string
		bi                  *debug.BuildInfo
		wantCommit, wantStr string
	}{
		{
			name: "ldflags win over the VCS info", version: "v1.2.3", commit: "abc1234", date: "2026-12-20T10:00:00Z",
			bi:         vcs("ffffffff", "2026-12-19T09:00:00Z", false),
			wantCommit: "abc1234",
			wantStr:    "cs-playbook v1.2.3 (commit abc1234, built 2026-12-20T10:00:00Z, go1.test)",
		},
		{
			name: "VCS info fills the gaps", version: "dev",
			bi:         vcs("ffffffff", "2026-12-19T09:00:00Z", false),
			wantCommit: "ffffffff",
			wantStr:    "cs-playbook dev (commit ffffffff, committed 2026-12-19T09:00:00Z, go1.test)",
		},
		{
			name: "a modified tree marks the commit", version: "dev", commit: "abc1234",
			bi:         vcs("ffffffff", "", true),
			wantCommit: "abc1234-dirty",
			wantStr:    "cs-playbook dev (commit abc1234-dirty, build date unknown, go1.test)",
		},
		{
			name: "nothing known", version: "dev",
			wantCommit: "",
			wantStr:    "cs-playbook dev (commit unknown, build date unknown, go1.test)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := resolve(tc.version, tc.commit, tc.date, tc.bi, "go1.test")
			if info.Commit != tc.wantCommit {
				t.Errorf("Commit = %q, want %q", info.Commit, tc.wantCommit)
			}
			if got := info.String(); got != tc.wantStr {
				t.Errorf("String() = %q\n                want %q", got, tc.wantStr)
			}
		})
	}
}

func TestBuiltAt(t *testing.T) {
	want := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	if got := (Info{Date: "2026-12-20T10:00:00Z"}).BuiltAt(); got == nil || !got.Equal(want) {
		t.Errorf("BuiltAt() = %v, want %v", got, want)
	}
	for _, date := range []string{"", "yesterday"} {
		if got := (Info{Date: date}).BuiltAt(); got != nil {
			t.Errorf("BuiltAt() for %q = %v, want nil", date, got)
		}
	}
}
