package domain

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
)

// RecoveryCodes is how many recovery codes an account gets at a time.
const RecoveryCodes = 10

// Recovery codes are 80 random bits in Crockford's base32, lower case: 16 characters, shown in groups of
// four. The alphabet leaves out i, l, o and u, so nothing reads as something else.
const (
	recoveryAlphabet = "0123456789abcdefghjkmnpqrstvwxyz"
	recoveryLen      = 16
)

var recoveryEncoding = base32.NewEncoding(recoveryAlphabet).WithPadding(base32.NoPadding)

// NewRecoveryCode returns a fresh code as it is shown: xxxx-xxxx-xxxx-xxxx.
func NewRecoveryCode() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	s := recoveryEncoding.EncodeToString(b)
	return s[0:4] + "-" + s[4:8] + "-" + s[8:12] + "-" + s[12:16]
}

// NormalizeRecoveryCode returns the code someone typed in the form it is stored in, forgiving what
// people get wrong: case, spaces and dashes don't matter, and o, i and l read as 0, 1 and 1. ok is
// false when it can't be a code.
func NormalizeRecoveryCode(typed string) (code string, ok bool) {
	var b strings.Builder
	for _, r := range strings.ToLower(typed) {
		switch r {
		case ' ', '-', '\t':
			continue
		case 'o':
			r = '0'
		case 'i', 'l':
			r = '1'
		}
		if !strings.ContainsRune(recoveryAlphabet, r) {
			return "", false
		}
		b.WriteRune(r)
	}
	if b.Len() != recoveryLen {
		return "", false
	}
	return b.String(), true
}
