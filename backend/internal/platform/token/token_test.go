package token

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestNew(t *testing.T) {
	for _, size := range []int{Short, Long} {
		a, b := New(size), New(size)
		if a == b {
			t.Errorf("two tokens of %d bytes are equal", size)
		}
		raw, err := base64.RawURLEncoding.DecodeString(a)
		if err != nil || len(raw) != size {
			t.Errorf("token %q: %d bytes, err %v; want %d bytes", a, len(raw), err, size)
		}
	}
}

func TestHash(t *testing.T) {
	if !bytes.Equal(Hash("abc"), Hash("abc")) || bytes.Equal(Hash("abc"), Hash("abd")) {
		t.Error("Hash is not a function of its input")
	}
	if len(Hash("abc")) != 32 {
		t.Errorf("hash of %d bytes, want 32", len(Hash("abc")))
	}
}
