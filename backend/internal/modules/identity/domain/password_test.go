package domain

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

func code(err error) string {
	var re *RuleError
	if errors.As(err, &re) {
		return re.Code
	}
	return ""
}

func TestCheckPassword(t *testing.T) {
	common := func(pw string) bool { return strings.ToLower(pw) == "qwerty123456" }
	for _, tc := range []struct {
		password, username, want string
	}{
		{"correct horse battery", "player", ""},
		{strings.Repeat("a", 11), "player", CodePasswordShort},
		{strings.Repeat("a", 12), "player", ""},
		{strings.Repeat("a", 256), "player", ""},
		{strings.Repeat("a", 257), "player", CodePasswordLong},
		// Characters, not bytes: 12 emoji are 48 bytes, 11 umlauts 22.
		{strings.Repeat("🙂", 12), "player", ""},
		{strings.Repeat("ä", 11), "player", CodePasswordShort},
		{"my name is Player-One!", "player-one", CodePasswordHasName},
		{"i play on cs-playbook", "player", CodePasswordHasName},
		{"CSPLAYBOOK forever", "player", CodePasswordHasName},
		{"QWERTY123456", "player", CodePasswordCommon},
		{"qwerty1234567", "player", ""},
	} {
		err := CheckPassword(tc.password, tc.username, common)
		if code(err) != tc.want || (err == nil) != (tc.want == "") {
			t.Errorf("CheckPassword(%q, %q) = %v (code %q), want code %q", tc.password, tc.username, err, code(err), tc.want)
		}
		if err != nil && field(err) != "password" {
			t.Errorf("CheckPassword(%q): field %q", tc.password, field(err))
		}
	}
	if err := CheckPassword("qwerty123456", "player", nil); err != nil {
		t.Errorf("without a list: %v", err)
	}
}

func TestRecoveryCodes(t *testing.T) {
	shown := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{4}(-[0-9a-hjkmnp-tv-z]{4}){3}$`)
	seen := map[string]bool{}
	for range 100 {
		c := NewRecoveryCode()
		if !shown.MatchString(c) {
			t.Fatalf("code %q is not xxxx-xxxx-xxxx-xxxx in Crockford's alphabet", c)
		}
		if seen[c] {
			t.Fatalf("code %q came twice", c)
		}
		seen[c] = true
		if n, ok := NormalizeRecoveryCode(c); !ok || n != strings.ReplaceAll(c, "-", "") {
			t.Fatalf("NormalizeRecoveryCode(%q) = %q, %v", c, n, ok)
		}
	}

	for typed, want := range map[string]string{
		"abcd-efgh-jkmn-pqrs":      "abcdefghjkmnpqrs",
		"ABCD EFGH JKMN PQRS":      "abcdefghjkmnpqrs",
		" abcdefghjkmnpqrs ":       "abcdefghjkmnpqrs",
		"0O0o-1iIl-L1ab-cdef":      "0000111111abcdef",
		"abcd-efgh-jkmn-pqr":       "",
		"abcd-efgh-jkmn-pqrst":     "",
		"abcd-efgh-jkmn-pqru":      "",
		"abcd-efgh-jkmn-pqr!":      "",
		"abcd\u00a0efgh-jkmn-pqrs": "",
	} {
		got, ok := NormalizeRecoveryCode(typed)
		if got != want || ok != (want != "") {
			t.Errorf("NormalizeRecoveryCode(%q) = %q, %v; want %q", typed, got, ok, want)
		}
	}
}

func TestLimitBlock(t *testing.T) {
	l := Limit{Free: 5, First: time.Second, Max: 15 * time.Minute}
	for failures, want := range map[int]time.Duration{
		0: 0, 1: 0, 5: 0,
		6: time.Second, 7: 2 * time.Second, 8: 4 * time.Second, 15: 512 * time.Second,
		16: 15 * time.Minute, 17: 15 * time.Minute, 1000: 15 * time.Minute,
	} {
		if got := l.Block(failures); got != want {
			t.Errorf("Block(%d) = %v, want %v", failures, got, want)
		}
	}
	if UsernameLimit.Free >= AddressLimit.Free {
		t.Error("an address must get more free failures than a username: many people may share one")
	}
}
