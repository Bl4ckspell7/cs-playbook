package seal

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func testKey(fill byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{fill}, KeySize))
}

func newBox(t *testing.T, keys ...string) *Box {
	t.Helper()
	b, err := New(strings.Join(keys, ","))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSealAndOpen(t *testing.T) {
	b := newBox(t, testKey(1))
	const secret = "the server password"
	s := b.Seal([]byte(secret), "team 1")
	if bytes.Contains(s.Data, []byte("password")) || s.KeyID == "" {
		t.Errorf("sealed %q under key %q", s.Data, s.KeyID)
	}
	if got, err := b.Open(s, "team 1"); err != nil || string(got) != secret {
		t.Errorf("opened %q, %v", got, err)
	}
	if again := b.Seal([]byte(secret), "team 1"); bytes.Equal(again.Data, s.Data) {
		t.Error("the same value sealed twice looks the same")
	}
	if got, err := b.Open(b.Seal(nil, "x"), "x"); err != nil || len(got) != 0 {
		t.Errorf("nothing, sealed: %q, %v", got, err)
	}

	if _, err := b.Open(s, "team 2"); err == nil || errors.Is(err, ErrUnknownKey) {
		t.Errorf("moved to another team: %v", err)
	}
	for i := range s.Data {
		changed := Sealed{KeyID: s.KeyID, Data: bytes.Clone(s.Data)}
		changed.Data[i] ^= 1
		if _, err := b.Open(changed, "team 1"); err == nil {
			t.Fatalf("opened with byte %d changed", i)
		}
	}
	if _, err := b.Open(Sealed{KeyID: s.KeyID, Data: s.Data[:5]}, "team 1"); err == nil {
		t.Error("opened a value cut short")
	}
}

// The first key seals; the older ones still open, until they are taken out.
func TestReplacingAKey(t *testing.T) {
	old := newBox(t, testKey(1)).Seal([]byte("x"), "c")
	both := newBox(t, testKey(2), " "+testKey(1)+"\n")
	if got, err := both.Open(old, "c"); err != nil || string(got) != "x" {
		t.Errorf("the old value: %q, %v", got, err)
	}
	fresh := both.Seal([]byte("y"), "c")
	onlyNew := newBox(t, testKey(2))
	if got, err := onlyNew.Open(fresh, "c"); err != nil || string(got) != "y" {
		t.Errorf("a value sealed since: %q, %v", got, err)
	}
	if _, err := onlyNew.Open(old, "c"); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("without the old key: %v, want ErrUnknownKey", err)
	}
}

func TestBadKeys(t *testing.T) {
	short := base64.StdEncoding.EncodeToString([]byte("only-some-bytes"))
	for name, tc := range map[string]struct{ keys, want string }{
		"none":           {"", "key 1 must be 32 bytes"},
		"not base64":     {"hunter2-hunter2", "key 1 must be 32 bytes"},
		"too short":      {testKey(1) + "," + short, "key 2 must be 32 bytes"},
		"a comma at end": {testKey(1) + ",", "key 2 must be 32 bytes"},
		"twice":          {testKey(1) + "," + testKey(1), "key 2 is listed twice"},
	} {
		_, err := New(tc.keys)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
			continue
		}
		for part := range strings.SplitSeq(tc.keys, ",") {
			if part != "" && strings.Contains(err.Error(), part) {
				t.Errorf("%s: the error shows the key: %v", name, err)
			}
		}
	}
}
