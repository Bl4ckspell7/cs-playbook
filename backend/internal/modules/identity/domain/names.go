package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The limits of usernames and display names. The database checks them too.
const (
	UsernameMin    = 3
	UsernameMax    = 24
	DisplayNameMax = 32
)

// reserved are usernames that could pass for the instance or its staff. Compared ignoring case.
var reserved = []string{
	"admin", "administrator", "cs-playbook", "csplaybook", "deleted", "me", "moderator", "root",
	"staff", "support", "system",
}

func usernameRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-'
}

// CheckUsername reports why name can't be a username, or nil. A username keeps the case it is typed
// in; uniqueness ignores case.
func CheckUsername(name string) error {
	for i := range len(name) {
		if !usernameRune(rune(name[i])) {
			return broken("username", "Use only letters a–z, digits, _ and -.")
		}
	}
	if len(name) < UsernameMin || len(name) > UsernameMax {
		return broken("username", "Use 3 to 24 characters.")
	}
	if slices.Contains(reserved, strings.ToLower(name)) {
		return broken("username", "This username is reserved.")
	}
	return nil
}

// SuggestUsername turns a provider's display name into a username to start from: every run of
// characters a username can't have becomes one _, and the result is cut to the maximum length.
// It returns "" when too little is left or the result is reserved.
func SuggestUsername(name string) string {
	var b strings.Builder
	gap := false
	for _, r := range name {
		if usernameRune(r) {
			if gap && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
			gap = false
		} else {
			gap = true
		}
	}
	s := b.String()
	if len(s) > UsernameMax {
		s = s[:UsernameMax]
	}
	s = strings.Trim(s, "_-")
	if CheckUsername(s) != nil {
		return ""
	}
	return s
}

// hidden reports characters a name must not carry: control characters and the bidirectional
// overrides and isolates, which can make a name read as another.
func hidden(r rune) bool {
	return unicode.IsControl(r) || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069
}

// CleanDisplayName trims name and reports why it can't be a display name.
func CleanDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.ContainsFunc(name, hidden) {
		return "", broken("displayName", "The name contains characters that can't be shown.")
	}
	if n := utf8.RuneCountInString(name); n < 1 || n > DisplayNameMax {
		return "", broken("displayName", "Use 1 to 32 characters.")
	}
	return name, nil
}

// SuggestDisplayName makes a display name to start from out of a provider's name.
func SuggestDisplayName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if hidden(r) {
			return -1
		}
		return r
	}, name))
	if utf8.RuneCountInString(name) > DisplayNameMax {
		name = strings.TrimSpace(string([]rune(name)[:DisplayNameMax]))
	}
	return name
}
