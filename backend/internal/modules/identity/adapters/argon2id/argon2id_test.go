package argon2id

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// cheap keeps the tests fast; the format and the checks are the same at any cost.
var cheap = Params{Memory: 64, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}

func TestHashAndVerify(t *testing.T) {
	h := New(cheap, 2)
	ctx := t.Context()
	encoded, err := h.Hash(ctx, "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Fatalf("encoded %q", encoded)
	}
	if again, _ := h.Hash(ctx, "correct horse battery staple"); again == encoded {
		t.Error("two hashes of one password are equal: the salt is not random")
	}
	for pw, want := range map[string]bool{
		"correct horse battery staple":  true,
		"correct horse battery staple ": false,
		"Correct horse battery staple":  false,
		"":                              false,
	} {
		ok, outdated, err := h.Verify(ctx, pw, encoded)
		if err != nil || ok != want || outdated {
			t.Errorf("Verify(%q) = %v, %v, %v; want %v", pw, ok, outdated, err, want)
		}
	}
}

func TestOWASPHash(t *testing.T) {
	encoded, err := New(OWASP, 1).Hash(t.Context(), "pw")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("encoded %q", encoded)
	}
}

func TestOutdatedParameters(t *testing.T) {
	ctx := t.Context()
	old, err := New(cheap, 1).Hash(ctx, "pw")
	if err != nil {
		t.Fatal(err)
	}
	stronger := cheap
	stronger.Time = 2
	ok, outdated, err := New(stronger, 1).Verify(ctx, "pw", old)
	if err != nil || !ok || !outdated {
		t.Fatalf("Verify with newer parameters = %v, %v, %v; want ok and outdated", ok, outdated, err)
	}
	// A wrong password says nothing about the parameters.
	if ok, outdated, _ := New(stronger, 1).Verify(ctx, "wrong", old); ok || outdated {
		t.Fatalf("wrong password: ok %v, outdated %v", ok, outdated)
	}
}

func TestBrokenHashes(t *testing.T) {
	h := New(cheap, 1)
	salt, key := "c2FsdHNhbHRzYWx0c2FsdA", "a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5"
	for _, encoded := range []string{
		"",
		"plain",
		"$argon2i$v=19$m=64,t=1,p=1$" + salt + "$" + key,
		"$argon2id$v=16$m=64,t=1,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=64,t=1$" + salt + "$" + key + "$extra",
		"$argon2id$v=19$m=x,t=1,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=64,t=1,q=1$" + salt + "$" + key,
		"$argon2id$v=19$m=0,t=1,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=4294967295,t=1,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=64,t=1000,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=64,t=1,p=1$!!$" + key,
		"$argon2id$v=19$m=64,t=1,p=1$" + salt + "$c2hvcnQ",
	} {
		if ok, _, err := h.Verify(t.Context(), "pw", encoded); err == nil || ok {
			t.Errorf("Verify(%q) = %v, %v; want an error", encoded, ok, err)
		}
	}
}

func TestOnlySoManyRunAtOnce(t *testing.T) {
	h := New(cheap, 1)
	if err := h.acquire(t.Context()); err != nil { // the only slot is busy
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := h.Hash(ctx, "pw"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Hash while the slot is busy: %v, want the deadline", err)
	}
	h.release()
	if _, err := h.Hash(t.Context(), "pw"); err != nil {
		t.Fatalf("Hash once the slot is free: %v", err)
	}
}
