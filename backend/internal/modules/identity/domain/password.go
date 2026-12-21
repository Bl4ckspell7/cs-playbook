package domain

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// The limits of a password, in characters (code points) of its NFKC form. There are no composition
// rules: length and the list of common passwords make a password strong, symbol quotas don't (NIST
// SP 800-63B).
const (
	PasswordMin = 12
	PasswordMax = 256
)

// The codes of the password rules.
const (
	CodePasswordShort   = "password-short"
	CodePasswordLong    = "password-long"
	CodePasswordHasName = "password-has-name"
	CodePasswordCommon  = "password-common"
)

// appNames may not be part of a password: they are the first guess on this site.
var appNames = []string{"cs-playbook", "csplaybook"}

// CheckPassword reports why password, NFKC-normalised already, can't be username's password, or nil.
// common reports whether a password is one of the most used ones; nil checks against no list.
func CheckPassword(password, username string, common func(string) bool) error {
	switch n := utf8.RuneCountInString(password); {
	case n < PasswordMin:
		return brokenCode("password", CodePasswordShort, "Use at least 12 characters.")
	case n > PasswordMax:
		return brokenCode("password", CodePasswordLong, "Use at most 256 characters.")
	}
	lower := strings.ToLower(password)
	inside := func(name string) bool { return name != "" && strings.Contains(lower, strings.ToLower(name)) }
	if inside(username) || slices.ContainsFunc(appNames, inside) {
		return brokenCode("password", CodePasswordHasName, "Don't use your username or the app's name in it.")
	}
	if common != nil && common(password) {
		return brokenCode("password", CodePasswordCommon, "This is one of the most used passwords. Choose another.")
	}
	return nil
}
