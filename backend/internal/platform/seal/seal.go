// Package seal encrypts single fields for the database, with AES-256-GCM and a key that only the
// server's configuration has: a database dump alone doesn't show them.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// KeySize is the length of a key in bytes, before its base64.
const KeySize = 32

// ErrUnknownKey is the failure to open what was sealed with a key the Box doesn't have.
var ErrUnknownKey = errors.New("seal: sealed with a key that isn't configured")

// Sealed is an encrypted value as it is stored.
type Sealed struct {
	KeyID string // which key opens it
	Data  []byte // nonce, ciphertext and tag
}

type key struct {
	id   string
	aead cipher.AEAD
}

// Box seals values with its first key and opens them with any of its keys.
type Box struct{ keys []key }

// New returns a Box with the keys listed in keys: base64, separated by commas, the newest first. Its
// errors name a key by its position, never by its text.
func New(keys string) (*Box, error) {
	b := &Box{}
	for i, text := range strings.Split(keys, ",") {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
		if err != nil || len(raw) != KeySize {
			return nil, fmt.Errorf("key %d must be %d bytes in base64", i+1, KeySize)
		}
		block, err := aes.NewCipher(raw)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, err
		}
		k := key{id: keyID(raw), aead: aead}
		if b.find(k.id) != nil {
			return nil, fmt.Errorf("key %d is listed twice", i+1)
		}
		b.keys = append(b.keys, k)
	}
	return b, nil
}

// keyID names a key without telling anything about it: the key is random, so its hash can't be guessed.
func keyID(raw []byte) string {
	sum := sha256.Sum256(append([]byte("cs-playbook field key id\n"), raw...))
	return hex.EncodeToString(sum[:8])
}

func (b *Box) find(id string) cipher.AEAD {
	for _, k := range b.keys {
		if k.id == id {
			return k.aead
		}
	}
	return nil
}

// Seal encrypts plain. context says what the value belongs to, such as a row's id; Open needs the same
// one, so a value moved to another row doesn't open there.
func (b *Box) Seal(plain []byte, context string) Sealed {
	k := b.keys[0]
	data := k.aead.Seal(nil, nil, plain, []byte(context)) //nolint:gosec // no nonce: this AEAD makes a random one
	return Sealed{KeyID: k.id, Data: data}
}

// Open decrypts what Seal made with the same context. It fails with ErrUnknownKey when the key is
// missing, and with another error when the value was changed or belongs elsewhere.
func (b *Box) Open(s Sealed, context string) ([]byte, error) {
	aead := b.find(s.KeyID)
	if aead == nil {
		return nil, ErrUnknownKey
	}
	plain, err := aead.Open(nil, nil, s.Data, []byte(context))
	if err != nil {
		return nil, errors.New("seal: the value was changed, or belongs to something else")
	}
	return plain, nil
}
