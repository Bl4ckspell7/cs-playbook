// Package domain holds the identity module's rules: what makes a username, a display name, a password,
// a recovery code, a usable invite and a safe way back after signing in, and how failed sign-ins slow
// down. It imports the standard library only.
package domain

// RuleError says which rule an input breaks, in words for the user. Code names the rule for clients
// that word the message themselves; only some rules have one.
type RuleError struct {
	Field   string
	Code    string
	Message string
}

func (e *RuleError) Error() string { return e.Message }

func broken(field, message string) error { return &RuleError{Field: field, Message: message} }

func brokenCode(field, code, message string) error {
	return &RuleError{Field: field, Code: code, Message: message}
}
