package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestCleanGameRoles(t *testing.T) {
	for _, tc := range []struct{ in, want []string }{
		{nil, []string{}},
		{[]string{"IGL"}, []string{"IGL"}},
		{[]string{" awp ", "igl", "Coach"}, []string{"AWP", "IGL", "Coach"}},
		{[]string{"entry", "ENTRY", "Entry", "coach", "Coach"}, []string{"Entry", "coach"}},
		{[]string{strings.Repeat("ä", 20)}, []string{strings.Repeat("ä", 20)}},
	} {
		if got, err := CleanGameRoles(tc.in); err != nil || got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%q: %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range [][]string{
		{""}, {"  "}, {strings.Repeat("ä", 21)}, {"a\nb"}, {"a\u202eb"}, {"IGL", "Entry", "AWP", "Support"},
	} {
		if got, err := CleanGameRoles(bad); err == nil {
			t.Errorf("%q was accepted as %q", bad, got)
		}
	}
}

func TestPlayerNameAndColour(t *testing.T) {
	if got, err := CleanPlayerName(" Stand-in "); err != nil || got != "Stand-in" {
		t.Errorf("%q, %v", got, err)
	}
	for _, bad := range []string{"", " ", strings.Repeat("x", 33), "a\tb"} {
		if _, err := CleanPlayerName(bad); err == nil {
			t.Errorf("the name %q was accepted", bad)
		}
	}
	for _, c := range Colours {
		if err := CheckColour(c); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
	for _, bad := range []string{"", "red", "Blue"} {
		if CheckColour(bad) == nil {
			t.Errorf("the colour %q was accepted", bad)
		}
	}
}
