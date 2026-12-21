package domain

import (
	"net/url"
	"path"
	"strings"
)

// ReturnPathMax is the longest way back kept; the web app sends "/" for a longer one.
const ReturnPathMax = 2048

// ReturnPath returns raw if it is a path on this site to go to after signing in, and "/" otherwise:
// no other host (//host, or a backslash or tab that browsers fold into one), nothing but printable
// ASCII, no longer than ReturnPathMax, and none of the sign-in pages themselves.
func ReturnPath(raw string) string {
	if len(raw) > ReturnPathMax || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") ||
		strings.Contains(raw, `\`) {
		return "/"
	}
	for i := range len(raw) {
		if raw[i] <= ' ' || raw[i] >= 0x7f {
			return "/"
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return "/"
	}
	clean := path.Clean(u.Path)
	for _, page := range []string{"/sign-in", "/sign-up", "/auth"} {
		if clean == page || strings.HasPrefix(clean, page+"/") {
			return "/"
		}
	}
	return raw
}
