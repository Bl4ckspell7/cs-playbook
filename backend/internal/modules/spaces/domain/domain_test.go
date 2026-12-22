package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type cleaning struct {
	in, want string
	ok       bool
}

func check(t *testing.T, name string, clean func(string) (string, error), tests []cleaning) {
	t.Helper()
	for _, tt := range tests {
		if got, err := clean(tt.in); (err == nil) != tt.ok || got != tt.want {
			t.Errorf("%s(%q) = %q, %v; want %q, ok %v", name, tt.in, got, err, tt.want, tt.ok)
		}
	}
}

func TestCleanName(t *testing.T) {
	check(t, "CleanName", CleanName, []cleaning{
		{"  Rotfuchs ", "Rotfuchs", true},
		{"Zoë & Co ☕", "Zoë & Co ☕", true},
		{strings.Repeat("é", 40), strings.Repeat("é", 40), true},
		{strings.Repeat("é", 41), "", false},
		{"x", "", false},
		{" x ", "", false},
		{"", "", false},
		{"two\nlines", "", false},
		{"evil\u202Eesrever", "", false},
	})
}

func TestCleanTag(t *testing.T) {
	check(t, "CleanTag", CleanTag, []cleaning{
		{" rfx ", "RFX", true},
		{"G2", "G2", true},
		{"", "", true},
		{"ABCDE", "ABCDE", true},
		{"ABCDEF", "", false},
		{"A", "", false},
		{"R F", "", false},
		{"ÄÖ", "", false},
	})
}

func TestCheckSlug(t *testing.T) {
	for slug, ok := range map[string]bool{
		"rotfuchs":              true,
		"team-72c":              true,
		"abc":                   true,
		strings.Repeat("a", 32): true,
		strings.Repeat("a", 33): false,
		"ab":                    false,
		"":                      false,
		"Rotfuchs":              false,
		"rot_fuchs":             false,
		"rot--fuchs":            false,
		"-rotfuchs":             false,
		"rotfuchs-":             false,
		"rot/fuchs":             false,
		"rotfüchse":             false,
	} {
		if err := CheckSlug(slug); (err == nil) != ok {
			t.Errorf("CheckSlug(%q) = %v, want ok %v", slug, err, ok)
		}
	}
	for _, slug := range reserved {
		var re *RuleError
		if err := CheckSlug(slug); !errors.As(err, &re) || re.Code != CodeSlugReserved {
			t.Errorf("CheckSlug(%q) = %v, want the code %s", slug, err, CodeSlugReserved)
		}
	}
}

func TestCleanAbout(t *testing.T) {
	check(t, "CleanAbout", CleanAbout, []cleaning{
		{" We play\r\nMirage.\n\nOften. \n", "We play\nMirage.\n\nOften.", true},
		{"", "", true},
		{strings.Repeat("é", 1000), strings.Repeat("é", 1000), true},
		{strings.Repeat("é", 1001), "", false},
		{"bell\a", "", false},
		{"evil\u202Eesrever", "", false},
	})
}

func TestCleanLinks(t *testing.T) {
	got, err := CleanLinks([]Link{
		{" FACEIT ", " https://www.faceit.com/en/teams/1?tab=stats#top "},
		{"Old site", "http://example.org"},
	})
	want := []Link{{"FACEIT", "https://www.faceit.com/en/teams/1?tab=stats#top"}, {"Old site", "http://example.org"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}

	for _, u := range []string{
		"javascript:alert(1)", "JavaScript:alert(1)", " javascript://example.org/%0aalert(1)", "data:text/html,x",
		"vbscript:x", "file:///etc/passwd", "ftp://example.org", "//example.org", "/library", "example.org", "",
		"https://", "https:///example.org", "https:example.org", "https://:443/", "https://bank.example@evil.example/",
		"https://exa mple.org", "https://example.org/\njavascript:x", "https://example.org/" + strings.Repeat("a", 500),
	} {
		if got, err := CleanLinks([]Link{{"Link", u}}); err == nil {
			t.Errorf("the address %q was accepted as %v", u, got)
		}
	}
	for _, label := range []string{"", "  ", strings.Repeat("x", 41), "two\nlines", "evil\u202Eesrever"} {
		if _, err := CleanLinks([]Link{{label, "https://example.org"}}); err == nil {
			t.Errorf("the name %q was accepted", label)
		}
	}
	ten := slices.Repeat([]Link{{"Link", "https://example.org"}}, 10)
	if _, err := CleanLinks(ten); err != nil {
		t.Errorf("10 links: %v", err)
	}
	if _, err := CleanLinks(append(ten, ten[0])); err == nil {
		t.Error("11 links were accepted")
	}
}

func TestCleanDiscordInvite(t *testing.T) {
	check(t, "CleanDiscordInvite", CleanDiscordInvite, []cleaning{
		{"https://discord.gg/rotfuchs", "https://discord.gg/rotfuchs", true},
		{" discord.gg/AbC-123/ ", "https://discord.gg/AbC-123", true},
		{"https://discord.com/invite/abc123?event=1", "https://discord.gg/abc123", true},
		{"http://www.discordapp.com/invite/abc123", "https://discord.gg/abc123", true},
		{"", "", true},
		{"https://discord.gg/", "", false},
		{"https://discord.com/channels/1/2", "", false},
		{"https://discord.gg.evil.example/abc123", "", false},
		{"https://evil.example/discord.gg/abc123", "", false},
		{"https://discord.gg/abc/def", "", false},
		{"javascript:alert(1)//discord.gg/abc123", "", false},
	})
}
