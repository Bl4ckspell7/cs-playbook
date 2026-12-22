package actor_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

func TestRequireRecent(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	since := func(d time.Duration) actor.Actor { return actor.Actor{AccountID: uuid.New(), SignedInAt: now.Add(-d)} }
	for _, tc := range []struct {
		name string
		a    actor.Actor
		kind apperr.Kind // 0 when it passes
		code string
		left time.Duration
	}{
		{"just now", since(0), 0, "", actor.RecentSignIn},
		{"at the limit", since(actor.RecentSignIn), 0, "", 0},
		{"too long ago", since(actor.RecentSignIn + time.Second), apperr.Forbidden, actor.CodeSignInAgain, 0},
		{"a visitor", actor.Actor{}, apperr.Unauthenticated, "", 0},
	} {
		err := tc.a.RequireRecent(now, "Sign in again to do this.")
		switch ae := apperr.As(err); {
		case tc.kind == 0 && err != nil, tc.kind != 0 && (ae == nil || ae.Kind != tc.kind || ae.Code != tc.code):
			t.Errorf("%s: %v, want kind %d with code %q", tc.name, err, tc.kind, tc.code)
		}
		if got := tc.a.RecentFor(now); got != tc.left {
			t.Errorf("%s: RecentFor %v, want %v", tc.name, got, tc.left)
		}
	}
}
