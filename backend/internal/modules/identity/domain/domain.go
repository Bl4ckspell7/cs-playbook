// Package domain holds the identity module's rules: what makes a username, a display name, a usable
// invite and a safe way back after signing in. It imports the standard library only.
package domain

// RuleError says which rule an input breaks, in words for the user.
type RuleError struct {
	Field   string
	Message string
}

func (e *RuleError) Error() string { return e.Message }

func broken(field, message string) error { return &RuleError{Field: field, Message: message} }
