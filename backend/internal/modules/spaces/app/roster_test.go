package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

func TestRoster(t *testing.T) {
	h := newHarness(t)
	kim, jo, sam := h.account("kim"), h.account("joey"), h.account("sam")
	team := h.team(kim, "rotfuchs")
	h.join(jo, team, policy.Viewer)
	read := func() string {
		t.Helper()
		return h.rosterOf(h.svc.Roster(t.Context(), jo, "rotfuchs"))
	}
	set := func(number int, c app.PlaceChange, want string) {
		t.Helper()
		if got := h.rosterOf(h.svc.UpdatePlace(t.Context(), kim, "rotfuchs", number, c)); got != want {
			t.Errorf("place %d %+v: %q, want %q", number, c, got, want)
		}
		if got := read(); got != want {
			t.Errorf("read back %q, want %q", got, want)
		}
	}
	if got, want := read(), "1 blue, 2 green, 3 yellow, 4 orange, 5 purple"; got != want {
		t.Errorf("a new team's roster %q, want %q", got, want)
	}

	set(1, app.PlaceChange{Player: &app.Player{Account: jo.AccountID}, Colour: ptr("blue"), Roles: &[]string{"igl", "Support"}},
		"1 blue joey IGL+Support, 2 green, 3 yellow, 4 orange, 5 purple")
	set(2, app.PlaceChange{Player: &app.Player{Name: " Stand-in "}, Colour: ptr("green"), Roles: &[]string{"coach"}},
		"1 blue joey IGL+Support, 2 green Stand-in coach, 3 yellow, 4 orange, 5 purple")
	// Taking a colour swaps it.
	set(2, app.PlaceChange{Player: &app.Player{Name: "Stand-in"}, Colour: ptr("purple"), Roles: &[]string{}},
		"1 blue joey IGL+Support, 2 purple Stand-in, 3 yellow, 4 orange, 5 green")
	// A member who moves leaves the old place, whose colour and roles stay. Here with a swap, too.
	set(3, app.PlaceChange{Player: &app.Player{Account: jo.AccountID}, Colour: ptr("blue"), Roles: &[]string{"AWP"}},
		"1 yellow IGL+Support, 2 purple Stand-in, 3 blue joey AWP, 4 orange, 5 green")
	set(2, app.PlaceChange{Player: &app.Player{}, Colour: ptr("purple"), Roles: &[]string{}},
		"1 yellow IGL+Support, 2 purple, 3 blue joey AWP, 4 orange, 5 green")
	// Only what is sent changes: two people with different changes don't undo each other.
	set(3, app.PlaceChange{Roles: &[]string{"AWP", "Lurker"}},
		"1 yellow IGL+Support, 2 purple, 3 blue joey AWP+Lurker, 4 orange, 5 green")
	set(3, app.PlaceChange{Colour: ptr("purple")},
		"1 yellow IGL+Support, 2 blue, 3 purple joey AWP+Lurker, 4 orange, 5 green")
	set(3, app.PlaceChange{Player: &app.Player{Account: jo.AccountID}},
		"1 yellow IGL+Support, 2 blue, 3 purple joey AWP+Lurker, 4 orange, 5 green")
	set(3, app.PlaceChange{}, "1 yellow IGL+Support, 2 blue, 3 purple joey AWP+Lurker, 4 orange, 5 green")
	set(3, app.PlaceChange{Colour: ptr("blue"), Roles: &[]string{"AWP"}},
		"1 yellow IGL+Support, 2 purple, 3 blue joey AWP, 4 orange, 5 green")
	set(4, app.PlaceChange{Player: &app.Player{Account: kim.AccountID}, Colour: ptr("orange"), Roles: &[]string{}},
		"1 yellow IGL+Support, 2 purple, 3 blue joey AWP, 4 orange kim, 5 green")

	for name, tc := range map[string]struct {
		number int
		c      app.PlaceChange
		want   apperr.Kind
	}{
		"both":           {1, app.PlaceChange{Player: &app.Player{Account: jo.AccountID, Name: "x"}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.Invalid},
		"a long name":    {1, app.PlaceChange{Player: &app.Player{Name: "123456789012345678901234567890123"}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.Invalid},
		"only spaces":    {1, app.PlaceChange{Player: &app.Player{Name: "  "}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.Invalid},
		"a bad colour":   {1, app.PlaceChange{Colour: ptr("red")}, apperr.Invalid},
		"four roles":     {1, app.PlaceChange{Player: &app.Player{}, Colour: ptr("blue"), Roles: &[]string{"a", "b", "c", "d"}}, apperr.Invalid},
		"an outsider":    {1, app.PlaceChange{Player: &app.Player{Account: sam.AccountID}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.Conflict},
		"nobody we know": {1, app.PlaceChange{Player: &app.Player{Account: uuid.New()}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.Conflict},
		"place 0":        {0, app.PlaceChange{Player: &app.Player{}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.NotFound},
		"place 6":        {6, app.PlaceChange{Player: &app.Player{}, Colour: ptr("blue"), Roles: &[]string{}}, apperr.NotFound},
	} {
		if _, err := h.svc.UpdatePlace(t.Context(), kim, "rotfuchs", tc.number, tc.c); kindOf(err) != tc.want {
			t.Errorf("%s: %v, want kind %d", name, err, tc.want)
		}
	}

	// Leaving and being removed empty the place. Its colour and roles are the team's.
	if err := h.svc.RemoveMember(t.Context(), kim, "rotfuchs", jo.AccountID); err != nil {
		t.Fatal(err)
	}
	h.join(sam, team, policy.Admin)
	want := "1 yellow IGL+Support, 2 purple, 3 blue AWP, 4 orange kim, 5 green"
	if got := h.rosterOf(h.svc.Roster(t.Context(), sam, "rotfuchs")); got != want {
		t.Errorf("without joey %q, want %q", got, want)
	}
	if _, err := h.svc.UpdatePlace(t.Context(), sam, "rotfuchs", 3, app.PlaceChange{Player: &app.Player{Account: sam.AccountID}, Colour: ptr("blue"), Roles: &[]string{}}); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.RemoveMember(t.Context(), sam, "rotfuchs", sam.AccountID); err != nil {
		t.Fatal(err)
	}
	want = "1 yellow IGL+Support, 2 purple, 3 blue, 4 orange kim, 5 green"
	if got := h.rosterOf(h.svc.Roster(t.Context(), kim, "rotfuchs")); got != want {
		t.Errorf("without sam %q, want %q", got, want)
	}
}

// slowRoster pauses after reading the roster in a transaction, so that two changes overlap unless the
// lock on the team keeps them apart.
type slowRoster struct {
	app.Store
	inTx bool
}

func (s slowRoster) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.Store.InTx(ctx, func(st app.Store) error { return fn(slowRoster{st, true}) })
}

func (s slowRoster) RosterOf(ctx context.Context, space uuid.UUID) ([]app.Place, error) {
	places, err := s.Store.RosterOf(ctx, space)
	if s.inTx {
		time.Sleep(200 * time.Millisecond)
	}
	return places, err
}

// Two admins edit at once: neither undoes the other's place, though each saves the whole roster.
func TestRosterChangesTakeTurns(t *testing.T) {
	h := newHarnessWith(t, func(s app.Store) app.Store { return slowRoster{Store: s} })
	kim := h.account("kim")
	h.team(kim, "rotfuchs")
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, c := range []app.PlaceChange{{Player: &app.Player{Name: "one"}}, {Player: &app.Player{Name: "two"}}} {
		wg.Go(func() { _, errs[i] = h.svc.UpdatePlace(t.Context(), kim, "rotfuchs", i+1, c) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	want := "1 blue one, 2 green two, 3 yellow, 4 orange, 5 purple"
	if got := h.rosterOf(h.svc.Roster(t.Context(), kim, "rotfuchs")); got != want {
		t.Errorf("roster %q, want %q", got, want)
	}
}
