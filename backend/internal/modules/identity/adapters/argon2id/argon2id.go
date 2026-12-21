// Package argon2id hashes passwords with argon2id and stores them as PHC strings
// ($argon2id$v=19$m=…,t=…,p=…$salt$key), so the parameters can be raised later without breaking the
// hashes already stored.
package argon2id

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Params are argon2id's cost parameters and sizes.
type Params struct {
	Memory  uint32 // KiB
	Time    uint32 // passes over the memory
	Threads uint8
	SaltLen uint32 // bytes
	KeyLen  uint32 // bytes
}

// OWASP is the Password Storage Cheat Sheet's first argon2id choice: 19 MiB, 2 passes, 1 thread.
var OWASP = Params{Memory: 19 * 1024, Time: 2, Threads: 1, SaltLen: 16, KeyLen: 32}

// Hasher hashes and verifies passwords. Each hash holds Params.Memory while it runs, so only a few run
// at once and the rest wait their turn.
type Hasher struct {
	params Params
	slots  chan struct{}
}

// New returns a hasher with params that runs at most parallel hashes at once.
func New(params Params, parallel int) *Hasher {
	return &Hasher{params: params, slots: make(chan struct{}, max(parallel, 1))}
}

func (h *Hasher) acquire(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (h *Hasher) release() { <-h.slots }

var enc = base64.RawStdEncoding

// Hash returns password's PHC string with a fresh salt.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	salt := make([]byte, h.params.SaltLen)
	_, _ = rand.Read(salt) // crypto/rand.Read never fails
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	p := h.params
	key := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, p.KeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// Verify reports whether password matches encoded, and whether encoded should be replaced by a fresh
// Hash because it was made with other parameters than the hasher's.
func (h *Hasher) Verify(ctx context.Context, password, encoded string) (ok, outdated bool, err error) {
	p, salt, want, err := parse(encoded)
	if err != nil {
		return false, false, err
	}
	if err := h.acquire(ctx); err != nil {
		return false, false, err
	}
	defer h.release()
	got := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, p.KeyLen)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, false, nil
	}
	return true, p != h.params, nil
}

// The limits a stored hash may claim: a corrupted or planted row must not make a verify allocate
// gigabytes or spin for minutes.
const (
	maxMemory = 1 << 20 // KiB: 1 GiB
	maxTime   = 64
	minSalt   = 8
	minKey    = 16
	maxBytes  = 1024
)

var errFormat = errors.New("argon2id: not an argon2id PHC string")

func parse(encoded string) (p Params, salt, key []byte, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return Params{}, nil, nil, errFormat
	}
	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return Params{}, nil, nil, fmt.Errorf("argon2id: version %q", parts[2])
	}
	var m, t, threads uint64
	for _, kv := range strings.Split(parts[3], ",") {
		name, value, _ := strings.Cut(kv, "=")
		n, perr := strconv.ParseUint(value, 10, 32)
		if perr != nil {
			return Params{}, nil, nil, errFormat
		}
		switch name {
		case "m":
			m = n
		case "t":
			t = n
		case "p":
			threads = n
		default:
			return Params{}, nil, nil, errFormat
		}
	}
	if m == 0 || m > maxMemory || t == 0 || t > maxTime || threads == 0 || threads > 255 {
		return Params{}, nil, nil, fmt.Errorf("argon2id: parameters m=%d,t=%d,p=%d out of range", m, t, threads)
	}
	if salt, err = enc.DecodeString(parts[4]); err != nil || len(salt) < minSalt || len(salt) > maxBytes {
		return Params{}, nil, nil, errFormat
	}
	if key, err = enc.DecodeString(parts[5]); err != nil || len(key) < minKey || len(key) > maxBytes {
		return Params{}, nil, nil, errFormat
	}
	p = Params{
		Memory: uint32(m), Time: uint32(t), Threads: uint8(threads), //nolint:gosec // range-checked above
		SaltLen: uint32(len(salt)), KeyLen: uint32(len(key)), //nolint:gosec // at most maxBytes
	}
	return p, salt, key, nil
}
