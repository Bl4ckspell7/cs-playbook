package config

import (
	"log/slog"
	"strconv"
)

// Secret holds a credential. Its methods print a placeholder, and the value sits behind a pointer, so
// even fmt, which can't call methods on an unexported struct field, prints only an address. Reveal
// returns the value for the one place that needs it.
type Secret struct{ value *string }

const redacted = "[redacted]"

// NewSecret wraps v.
func NewSecret(v string) Secret {
	if v == "" {
		return Secret{}
	}
	return Secret{value: &v}
}

// Reveal returns the secret's value.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// Empty reports whether the secret has no value.
func (s Secret) Empty() bool { return s.value == nil }

// String renders the secret as a placeholder.
func (s Secret) String() string { return redacted }

// GoString renders the secret as a placeholder under %#v.
func (s Secret) GoString() string { return redacted }

// MarshalJSON renders the secret as a placeholder.
func (s Secret) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(redacted)), nil }

// LogValue renders the secret as a placeholder in slog output.
func (s Secret) LogValue() slog.Value { return slog.StringValue(redacted) }
