package app_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

var sample = app.Details{Server: "203.0.113.10:27015", ServerPassword: "sample-pass", Voice: "TeamSpeak ts.example.com"}

func allOf(d app.Details) app.DetailsChange {
	return app.DetailsChange{Server: &d.Server, ServerPassword: &d.ServerPassword, Voice: &d.Voice}
}

// Every operation on details and roster, by everyone who could try it, on a private and a public team.
func TestWhoSeesAndChangesDetailsAndRoster(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	who := map[string]actor.Actor{
		"visitor": {}, "outsider": h.account("outsider"), "viewer": h.account("viewer"),
		"editor": h.account("editor"), "admin": h.account("admin-1"), "owner": h.account("owner"),
	}
	ops := []struct {
		name    string
		changes bool
		do      func(a actor.Actor, slug string) error
	}{
		{"read the details", false, func(a actor.Actor, slug string) error {
			d, err := h.svc.Details(ctx, a, slug)
			if (err == nil) != (d == sample) {
				t.Errorf("got %+v with %v", d, err)
			}
			return err
		}},
		{"read the roster", false, func(a actor.Actor, slug string) error {
			places, err := h.svc.Roster(ctx, a, slug)
			if (err == nil) != (len(places) == 5) {
				t.Errorf("got %+v with %v", places, err)
			}
			return err
		}},
		{"change the details", true, func(a actor.Actor, slug string) error {
			_, err := h.svc.UpdateDetails(ctx, a, slug, app.DetailsChange{Voice: ptr("changed")})
			return err
		}},
		{"change the roster", true, func(a actor.Actor, slug string) error {
			_, err := h.svc.UpdatePlace(ctx, a, slug, 1, app.PlaceChange{Player: &app.Player{Name: "Someone"}})
			return err
		}},
	}
	state := func(team app.Team) (all string) {
		t.Helper()
		err := h.pool.QueryRow(ctx, `SELECT concat_ws(' | ',
			(SELECT encode(sealed, 'hex') FROM spaces.team_secret WHERE space_id = $1),
			(SELECT string_agg(p::text, ', ' ORDER BY number) FROM spaces.roster_place p WHERE space_id = $1))`, team.Space).Scan(&all)
		if err != nil {
			t.Fatal(err)
		}
		return all
	}

	round := 0
	for name, a := range who {
		for _, public := range []bool{false, true} {
			round++
			slug := fmt.Sprintf("team-%d", round)
			team := h.team(who["owner"], slug)
			for _, role := range []policy.Role{policy.Admin, policy.Editor, policy.Viewer} {
				h.join(who[string(role)], team, role)
			}
			h.change(who["owner"], slug, app.TeamChange{Public: &public})
			if _, err := h.svc.UpdateDetails(ctx, who["owner"], slug, allOf(sample)); err != nil {
				t.Fatal(err)
			}
			for _, op := range ops {
				want := apperr.Kind(0)
				switch {
				case name == "visitor":
					want = apperr.Unauthenticated
				case name == "outsider" && !public:
					want = apperr.NotFound
				case name == "outsider", op.changes && (name == "viewer" || name == "editor"):
					want = apperr.Forbidden
				}
				before := state(team)
				err := op.do(a, slug)
				if got := kindOf(err); got != want {
					t.Errorf("%s, public %v, %s: %v; want kind %d", name, public, op.name, err, want)
				}
				if changed := state(team) != before; changed != (want == 0 && op.changes) {
					t.Errorf("%s, public %v, %s: changed %v", name, public, op.name, changed)
				}
				if want == apperr.NotFound {
					if unknown := op.do(a, "nobody-has-this"); *apperr.As(err) != *apperr.As(unknown) {
						t.Errorf("%s: a private team answers %#v, an unknown one %#v", op.name, err, unknown)
					}
				}
			}
			if _, err := h.pool.Exec(ctx, "DELETE FROM spaces.space WHERE id = $1", team.Space); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestDetails(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	team := h.team(kim, "rotfuchs")
	if d, err := h.svc.Details(t.Context(), kim, "rotfuchs"); err != nil || d != (app.Details{}) {
		t.Errorf("a new team's details: %+v, %v", d, err)
	}
	update := func(c app.DetailsChange) (app.Details, error) {
		return h.svc.UpdateDetails(t.Context(), kim, "rotfuchs", c)
	}
	messy := app.Details{Server: " 203.0.113.10:27015 ", ServerPassword: sample.ServerPassword, Voice: sample.Voice + "\r\n"}
	if d, err := update(allOf(messy)); err != nil || d != sample {
		t.Fatalf("stored %+v, %v; want %+v", d, err, sample)
	}

	// Only what is sent changes, and a refused change changes nothing.
	want := sample
	want.Voice = "Mumble"
	if d, err := update(app.DetailsChange{Voice: ptr("Mumble")}); err != nil || d != want {
		t.Errorf("after a new voice text: %+v, %v", d, err)
	}
	for _, bad := range []app.DetailsChange{
		{Server: ptr("203.0.113.10; quit"), Voice: ptr("x")},
		{ServerPassword: ptr("x; quit"), Voice: ptr("x")},
		{Voice: ptr(strings.Repeat("x", 501)), Server: ptr("")},
	} {
		if _, err := update(bad); kindOf(err) != apperr.Invalid {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if d, err := h.svc.Details(t.Context(), kim, "rotfuchs"); err != nil || d != want {
		t.Errorf("read back %+v, %v; want %+v", d, err, want)
	}

	// Emptied, nothing of it stays.
	if d, err := update(allOf(app.Details{})); err != nil || d != (app.Details{}) {
		t.Errorf("emptied: %+v, %v", d, err)
	}
	if n := h.count("SELECT count(*) FROM spaces.team_secret WHERE space_id = $1", team.Space); n != 0 {
		t.Error("empty details leave a row")
	}
}

func TestDetailsAreStoredEncryptedAndBoundToTheirTeam(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	first, second := h.team(kim, "first"), h.team(kim, "second")
	if _, err := h.svc.UpdateDetails(t.Context(), kim, "first", allOf(sample)); err != nil {
		t.Fatal(err)
	}
	var row []byte
	if err := h.pool.QueryRow(t.Context(), "SELECT sealed || convert_to(key_id, 'UTF8') FROM spaces.team_secret").Scan(&row); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{sample.Server, sample.ServerPassword, sample.Voice, "TeamSpeak", "server"} {
		if bytes.Contains(row, []byte(value)) {
			t.Errorf("the row shows %q", value)
		}
		if strings.Contains(h.log.String(), value) {
			t.Errorf("the log shows %q", value)
		}
	}

	// Someone who can write to the database can't show one team's details to another.
	_, err := h.pool.Exec(t.Context(), `INSERT INTO spaces.team_secret
		SELECT $2, key_id, sealed, updated_at FROM spaces.team_secret WHERE space_id = $1`, first.Space, second.Space)
	if err != nil {
		t.Fatal(err)
	}
	d, err := h.svc.Details(t.Context(), kim, "second")
	wantFailure(t, err, apperr.Conflict, app.CodeDetailsUnreadable)
	if d != (app.Details{}) {
		t.Errorf("got %+v", d)
	}
}

// Without the key nobody reads the details, and nobody loses them by accident either.
func TestDetailsWithoutTheirKey(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	team := h.team(kim, "rotfuchs")
	if _, err := h.svc.UpdateDetails(t.Context(), kim, "rotfuchs", allOf(sample)); err != nil {
		t.Fatal(err)
	}
	other := h.service(postgres.New(h.pool, h.publisher, fieldBox(t, 2)))
	_, err := other.Details(t.Context(), kim, "rotfuchs")
	wantFailure(t, err, apperr.Conflict, app.CodeDetailsUnreadable)
	if !strings.Contains(h.log.String(), "CSP_FIELD_KEY") || !strings.Contains(h.log.String(), team.Space.String()) {
		t.Errorf("the operator reads %q", h.log.String())
	}
	_, err = other.UpdateDetails(t.Context(), kim, "rotfuchs", app.DetailsChange{Voice: ptr("Mumble")})
	wantFailure(t, err, apperr.Conflict, app.CodeDetailsUnreadable)
	if d, err := h.svc.Details(t.Context(), kim, "rotfuchs"); err != nil || d != sample {
		t.Errorf("with the key back: %+v, %v", d, err)
	}

	again := app.Details{Server: "cs.example.org"}
	if d, err := other.UpdateDetails(t.Context(), kim, "rotfuchs", allOf(again)); err != nil || d != again {
		t.Errorf("entered again: %+v, %v", d, err)
	}
	if d, err := other.Details(t.Context(), kim, "rotfuchs"); err != nil || d != again {
		t.Errorf("read back: %+v, %v", d, err)
	}
}

// rosterOf renders the roster as "number colour name roles", for comparing.
func (h *harness) rosterOf(places []app.Place, err error) string {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
	lines := make([]string, len(places))
	for i, p := range places {
		if (p.Account != uuid.Nil) != (p.Username != "") {
			h.t.Errorf("place %+v", p)
		}
		lines[i] = strings.Join(strings.Fields(fmt.Sprintf("%d %s %s %s", p.Number, p.Colour, p.Name, strings.Join(p.Roles, "+"))), " ")
	}
	return strings.Join(lines, ", ")
}
