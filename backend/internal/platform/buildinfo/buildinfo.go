// Package buildinfo says what the binary knows about its own build: the version, commit and date that
// -ldflags stamped, with the gaps filled from the VCS info Go embeds.
package buildinfo

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"
)

// Info describes one build. Empty strings mean unknown.
type Info struct {
	Version    string
	Commit     string // with a -dirty suffix when built from a modified tree
	Date       string // build time from -ldflags, as stamped
	CommitTime string // commit time from the VCS info
	GoVersion  string
}

// Resolve combines the -ldflags values with the VCS build info.
func Resolve(version, commit, date string) Info {
	bi, _ := debug.ReadBuildInfo()
	return resolve(version, commit, date, bi, runtime.Version())
}

func resolve(version, commit, date string, bi *debug.BuildInfo, goVersion string) Info {
	info := Info{Version: version, Commit: commit, Date: date, GoVersion: goVersion}
	if bi == nil {
		return info
	}
	modified := false
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if info.Commit == "" {
				info.Commit = s.Value
			}
		case "vcs.time":
			info.CommitTime = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if modified && info.Commit != "" {
		info.Commit += "-dirty"
	}
	return info
}

// CommitOrUnknown returns the commit, or "unknown".
func (i Info) CommitOrUnknown() string {
	if i.Commit == "" {
		return "unknown"
	}
	return i.Commit
}

// BuiltAt returns the build time, or nil when no RFC 3339 date was stamped.
func (i Info) BuiltAt() *time.Time {
	t, err := time.Parse(time.RFC3339, i.Date)
	if err != nil {
		return nil
	}
	return &t
}

// String is the line `cs-playbook version` prints. Without a build date it shows the commit time,
// labelled as such.
func (i Info) String() string {
	when := "build date unknown"
	switch {
	case i.Date != "":
		when = "built " + i.Date
	case i.CommitTime != "":
		when = "committed " + i.CommitTime
	}
	return fmt.Sprintf("cs-playbook %s (commit %s, %s, %s)", i.Version, i.CommitOrUnknown(), when, i.GoVersion)
}
