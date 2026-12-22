package domain

import (
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestCheckInvite(t *testing.T) {
	for name, tc := range map[string]struct {
		days, uses *int
		note, want string
		ok         bool
	}{
		"no limits":        {nil, nil, "", "", true},
		"the shortest":     {ptr(1), ptr(1), " For Kim ", "For Kim", true},
		"the longest":      {ptr(30), ptr(50), strings.Repeat("ä", 80), strings.Repeat("ä", 80), true},
		"no days":          {ptr(0), nil, "", "", false},
		"odd days":         {ptr(14), nil, "", "", false},
		"nobody":           {nil, ptr(0), "", "", false},
		"too many people":  {nil, ptr(51), "", "", false},
		"a long note":      {nil, nil, strings.Repeat("ä", 81), "", false},
		"a disguised note": {nil, nil, "abc\u202edef", "", false},
		"two lines":        {nil, nil, "a\nb", "", false},
	} {
		if got, err := CheckInvite(tc.days, tc.uses, tc.note); (err == nil) != tc.ok || got != tc.want {
			t.Errorf("%s: %q, %v; want %q, ok %v", name, got, err, tc.want, tc.ok)
		}
	}
}

func TestInviteWorks(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		s    InviteState
		want bool
	}{
		"no limits":         {InviteState{Uses: 1000}, true},
		"one use left":      {InviteState{MaxUses: ptr(2), Uses: 1}, true},
		"used up":           {InviteState{MaxUses: ptr(2), Uses: 2}, false},
		"about to expire":   {InviteState{ExpiresAt: ptr(now.Add(1))}, true},
		"expires right now": {InviteState{ExpiresAt: &now}, false},
		"used up, not over": {InviteState{MaxUses: ptr(1), Uses: 1, ExpiresAt: ptr(now.Add(1))}, false},
		"over, not used up": {InviteState{MaxUses: ptr(1), ExpiresAt: &now}, false},
	} {
		if got := tc.s.Works(now); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}
