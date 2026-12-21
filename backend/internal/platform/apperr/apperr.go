// Package apperr lets use cases say what went wrong without knowing HTTP. The API maps each kind to a
// status; any other error is an internal one.
package apperr

import "errors"

// Kind is the category of an expected failure.
type Kind int

// The kinds. The zero Kind is no kind: errors without one are internal.
const (
	Invalid         Kind = iota + 1 // the input breaks a rule
	Unauthenticated                 // nobody is signed in
	Forbidden                       // the actor may not do this
	NotFound                        // the thing doesn't exist, or the actor may not know it does
	Conflict                        // the thing changed or exists already
	Gone                            // the thing existed but can't be used any more (expired, used up)
)

// Error is an expected failure. Detail is written for the user and shown to them.
type Error struct {
	Kind   Kind
	Detail string
}

func (e *Error) Error() string { return e.Detail }

// New returns an expected failure of kind with a detail for the user.
func New(kind Kind, detail string) error {
	return &Error{Kind: kind, Detail: detail}
}

// As returns the expected failure in err's chain, or nil when err is internal.
func As(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}
