// Package token makes the random secrets that sessions, sign-in flows and invites hand out. Only a
// token's SHA-256 is stored: a database leak then exposes nothing that works.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// The token sizes in bytes.
const (
	// Long is for secrets that live in cookies: sessions and sign-in states.
	Long = 32
	// Short is for links people copy and paste: invites.
	Short = 16
)

// New returns a random token of size bytes, URL-safe base64 without padding.
func New(size int) string {
	b := make([]byte, size)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

// Hash returns the SHA-256 of t, the form a token is stored and looked up in. A random token of 128
// bits or more needs no salt or slow hash: nothing about it can be guessed.
func Hash(t string) []byte {
	sum := sha256.Sum256([]byte(t))
	return sum[:]
}
