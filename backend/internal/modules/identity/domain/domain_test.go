package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func field(err error) string {
	var re *RuleError
	if errors.As(err, &re) {
		return re.Field
	}
	return ""
}

func TestCheckUsername(t *testing.T) {
	for name, ok := range map[string]bool{
		"Bl4ck_spell-7":         true,
		"abc":                   true,
		strings.Repeat("a", 24): true,
		"ab":                    false,
		strings.Repeat("a", 25): false,
		"has space":             false,
		"jörg":                  false,
		"a.b.c":                 false,
		"ADMIN":                 false,
		"Deleted":               false,
		"":                      false,
	} {
		err := CheckUsername(name)
		if (err == nil) != ok {
			t.Errorf("CheckUsername(%q) = %v, want ok %v", name, err, ok)
		}
		if err != nil && field(err) != "username" {
			t.Errorf("CheckUsername(%q): field %q", name, field(err))
		}
	}
}

func TestSuggestUsername(t *testing.T) {
	for name, want := range map[string]string{
		"Bl4ckspell":                   "Bl4ckspell",
		"s1mple | NAVI":                "s1mple_NAVI",
		"  ★ ZywOo ★  ":                "ZywOo",
		"Jörg Müller":                  "J_rg_M_ller",
		"-_-dash-_-":                   "dash",
		"ab":                           "",
		"★★★":                          "",
		"Admin":                        "",
		strings.Repeat("x", 30):        strings.Repeat("x", 24),
		strings.Repeat("x", 23) + " y": strings.Repeat("x", 23),
	} {
		if got := SuggestUsername(name); got != want {
			t.Errorf("SuggestUsername(%q) = %q, want %q", name, got, want)
		}
		if got := SuggestUsername(name); got != "" && CheckUsername(got) != nil {
			t.Errorf("SuggestUsername(%q) = %q, which is not a valid username", name, got)
		}
	}
}

func TestCleanDisplayName(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"  Robin  ", "Robin", true},
		{"Zoë ☕", "Zoë ☕", true},
		{strings.Repeat("é", 32), strings.Repeat("é", 32), true},
		{strings.Repeat("é", 33), "", false},
		{"   ", "", false},
		{"tab\tinside", "", false},
		{"evil\u202Eesrever", "", false},
	}
	for _, tt := range tests {
		got, err := CleanDisplayName(tt.in)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("CleanDisplayName(%q) = %q, %v; want %q, ok %v", tt.in, got, err, tt.want, tt.ok)
		}
		if err != nil && field(err) != "displayName" {
			t.Errorf("CleanDisplayName(%q): field %q", tt.in, field(err))
		}
	}
	if got := SuggestDisplayName(" a\u202Eb\x00c " + strings.Repeat("z", 40)); got != "abc "+strings.Repeat("z", 28) {
		t.Errorf("SuggestDisplayName = %q", got)
	}
}

func TestInviteStatus(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)
	tests := []struct {
		state InviteState
		want  InviteStatus
	}{
		{InviteState{MaxUses: 1, ExpiresAt: later}, InviteActive},
		{InviteState{MaxUses: 1, Uses: 1, ExpiresAt: later}, InviteUsedUp},
		{InviteState{MaxUses: 5, Uses: 1, ExpiresAt: now}, InviteExpired},
		{InviteState{MaxUses: 1, Uses: 1, ExpiresAt: now, RevokedAt: &now}, InviteRevoked},
		{InviteState{MaxUses: 1, ExpiresAt: later, RevokedAt: &now}, InviteRevoked},
	}
	for _, tt := range tests {
		if got := tt.state.Status(now); got != tt.want {
			t.Errorf("%+v: %s, want %s", tt.state, got, tt.want)
		}
	}
}

func TestCheckNewInvite(t *testing.T) {
	tests := []struct {
		days, uses int
		note       string
		field      string
	}{
		{7, 1, "  for Kim ", ""},
		{1, 50, "", ""},
		{2, 1, "", "expiresInDays"},
		{30, 0, "", "maxUses"},
		{30, 51, "", "maxUses"},
		{30, 1, strings.Repeat("n", 81), "note"},
		{30, 1, "a\u2066b", "note"},
	}
	for _, tt := range tests {
		note, err := CheckNewInvite(tt.days, tt.uses, tt.note)
		if field(err) != tt.field {
			t.Errorf("CheckNewInvite(%d, %d, %q): %v, want field %q", tt.days, tt.uses, tt.note, err, tt.field)
		}
		if err == nil && note != strings.TrimSpace(tt.note) {
			t.Errorf("note %q", note)
		}
	}
}

func TestReturnPath(t *testing.T) {
	for raw, want := range map[string]string{
		"/library?x=1#y":                "/library?x=1#y",
		"/":                             "/",
		"/@kim":                         "/@kim",
		"":                              "/",
		"library":                       "/",
		"//evil.example/x":              "/",
		"/\\evil.example":               "/",
		"/\t/evil.example":              "/",
		"https://evil.example/":         "/",
		"/sign-in?returnTo=%2F":         "/",
		"/sign-up":                      "/",
		"/./sign-in":                    "/",
		"/auth/dev/callback?state=":     "/",
		"/authors":                      "/authors",
		"/ü":                            "/",
		"/" + strings.Repeat("a", 2047): "/" + strings.Repeat("a", 2047),
		"/" + strings.Repeat("a", 2048): "/",
	} {
		if got := ReturnPath(raw); got != want {
			t.Errorf("ReturnPath(%q) = %q, want %q", raw, got, want)
		}
	}
}
