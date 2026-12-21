package commonpw

import (
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func TestTheListIsWellFormed(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if l.Len() < 20000 {
		t.Fatalf("only %d passwords", l.Len())
	}
	for i, w := range l.words {
		if i > 0 && w <= l.words[i-1] {
			t.Fatalf("entry %d %q does not come after %q: not sorted, or a duplicate", i, w, l.words[i-1])
		}
		if utf8.RuneCountInString(w) < 12 || w != strings.ToLower(w) || !norm.NFKC.IsNormalString(w) {
			t.Fatalf("entry %d %q is short, not lower case or not NFKC", i, w)
		}
	}
}

func TestContains(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for pw, want := range map[string]bool{
		"qwerty123456":                  true,
		"QWERTY123456":                  true,
		"password1234":                  true,
		"1q2w3e4r5t6y":                  true,
		"correct horse battery staple":  false,
		"qwerty12345":                   false, // too short to be on the list
		"tH1s-1s/N0t\u00a0on any list?": false,
	} {
		if got := l.Contains(pw); got != want {
			t.Errorf("Contains(%q) = %v, want %v", pw, got, want)
		}
	}
}
