package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	identitydb "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	identity "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

const publicURL = "https://cs.example.org"

type harness struct {
	t         *testing.T
	pool      *pgxpool.Pool
	publisher *events.Publisher
	svc       *app.Service
	now       time.Time
	log       bytes.Buffer
}

func newHarness(t *testing.T) *harness { return newHarnessWith(t, nil) }

// newHarnessWith gives the service the store wrap returns.
func newHarnessWith(t *testing.T, wrap func(app.Store) app.Store) *harness {
	t.Helper()
	registry, err := events.NewRegistry(postgres.PersonalSpaces())
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{
		t: t, pool: pgtest.New(t), now: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
		publisher: events.NewPublisher(registry, nil), // nothing is queued, so no job client is needed
	}
	var store app.Store = postgres.New(h.pool, h.publisher, fieldBox(t, 1))
	if wrap != nil {
		store = wrap(store)
	}
	h.svc = h.service(store)
	return h
}

// fieldBox encrypts with a key that differs by n.
func fieldBox(t *testing.T, n byte) *seal.Box {
	t.Helper()
	box, err := seal.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{n}, seal.KeySize)))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func (h *harness) service(store app.Store) *app.Service {
	return app.New(app.Options{
		Store: store, People: identitydb.New(h.pool, h.publisher), PublicURL: publicURL,
		Now: func() time.Time { return h.now }, Logger: slog.New(slog.NewTextHandler(&h.log, nil)),
	})
}

// account makes an account the way identity does: its row and the event in one transaction. The actor
// has just signed in.
func (h *harness) account(username string) actor.Actor {
	h.t.Helper()
	a := actor.Actor{SignedInAt: h.now}
	err := pgx.BeginFunc(h.t.Context(), h.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(h.t.Context(),
			"INSERT INTO identity.account (username, display_name) VALUES ($1, $1) RETURNING id", username).Scan(&a.AccountID)
		if err != nil {
			return err
		}
		_, err = h.publisher.Publish(h.t.Context(), tx, events.Event{
			Type: identity.AccountCreatedEvent, Payload: identity.AccountCreated{AccountID: a.AccountID},
		})
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return a
}

func (h *harness) team(a actor.Actor, slug string) app.Team {
	h.t.Helper()
	t, err := h.svc.CreateTeam(h.t.Context(), a, app.NewTeam{Name: "Team " + slug, Slug: slug})
	if err != nil {
		h.t.Fatalf("CreateTeam %s: %v", slug, err)
	}
	return t
}

// join puts a into a team with any role, which no invite does.
func (h *harness) join(a actor.Actor, team app.Team, role policy.Role) {
	h.t.Helper()
	_, err := h.pool.Exec(h.t.Context(),
		"INSERT INTO spaces.member (space_id, account_id, role) VALUES ($1, $2, $3)", team.Space, a.AccountID, string(role))
	if err != nil {
		h.t.Fatal(err)
	}
}

// move changes the team's address and lets a minute pass.
func (h *harness) move(a actor.Actor, from, to string) error {
	h.t.Helper()
	h.now = h.now.Add(time.Minute)
	_, err := h.svc.UpdateTeam(h.t.Context(), a, from, app.TeamChange{Slug: &to})
	return err
}

func (h *harness) count(query string, args ...any) (n int) {
	h.t.Helper()
	if err := h.pool.QueryRow(h.t.Context(), query, args...).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func wantFailure(t *testing.T, err error, kind apperr.Kind, code string) {
	t.Helper()
	ae := apperr.As(err)
	if ae == nil || ae.Kind != kind || ae.Code != code {
		t.Errorf("error %#v, want kind %d with code %q", err, kind, code)
	}
}

func TestAnAccountGetsItsPersonalSpace(t *testing.T) {
	h := newHarness(t)
	kim, jo := h.account("kim"), h.account("joey")
	mine, err := h.svc.Spaces(t.Context(), kim)
	if err != nil || mine.Personal == uuid.Nil || len(mine.Teams) != 0 {
		t.Fatalf("kim's spaces %+v, %v", mine, err)
	}
	for _, tc := range []struct {
		name string
		a    actor.Actor
		want policy.Role
	}{{"kim", kim, policy.Owner}, {"jo", jo, policy.Nobody}, {"a visitor", actor.Actor{}, policy.Nobody}} {
		if role, err := h.svc.Access(t.Context(), tc.a, mine.Personal); err != nil || role != tc.want {
			t.Errorf("%s in kim's space: %q, %v; want %q", tc.name, role, err, tc.want)
		}
	}
	_, err = h.svc.Spaces(t.Context(), actor.Actor{})
	wantFailure(t, err, apperr.Unauthenticated, "")
}

func TestCreateTeam(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	got, err := h.svc.CreateTeam(t.Context(), kim, app.NewTeam{Name: " Rotfuchs ", Tag: "rfx", Slug: "rotfuchs"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Rotfuchs" || got.Tag != "RFX" || got.Slug != "rotfuchs" || got.Role != policy.Owner || got.Members != 1 {
		t.Errorf("created %+v", got)
	}
	if got.Public {
		t.Error("a new team is public")
	}
	h.team(kim, "another")
	mine, err := h.svc.Spaces(t.Context(), kim)
	want := app.Membership{Space: got.Space, Slug: "rotfuchs", Name: "Rotfuchs", Tag: "RFX", Role: policy.Owner, Members: 1}
	if err != nil || len(mine.Teams) != 2 || mine.Teams[0] != want {
		t.Errorf("kim's teams %+v, %v; want %+v first", mine.Teams, err, want)
	}

	for name, in := range map[string]app.NewTeam{
		"name": {Name: "x", Slug: "fine"},
		"tag":  {Name: "Fine", Tag: "TOOLONG", Slug: "fine"},
		"slug": {Name: "Fine", Slug: "Not Fine"},
	} {
		if _, err := h.svc.CreateTeam(t.Context(), kim, in); apperr.As(err) == nil || apperr.As(err).Kind != apperr.Invalid {
			t.Errorf("a bad %s: %v", name, err)
		}
	}
	_, err = h.svc.CreateTeam(t.Context(), kim, app.NewTeam{Name: "Fine", Slug: "admin"})
	wantFailure(t, err, apperr.Invalid, domain.CodeSlugReserved)
	_, err = h.svc.CreateTeam(t.Context(), h.account("joey"), app.NewTeam{Name: "Fine", Slug: "rotfuchs"})
	wantFailure(t, err, apperr.Conflict, app.CodeSlugTaken)
	_, err = h.svc.CreateTeam(t.Context(), actor.Actor{}, app.NewTeam{Name: "Fine", Slug: "fine"})
	wantFailure(t, err, apperr.Unauthenticated, "")
	if n := h.count("SELECT count(*) FROM spaces.space WHERE kind = 'team'"); n != 2 {
		t.Errorf("%d teams after the refusals, want 2", n)
	}
}

// Who may see, change and delete a team, private and public. Someone who may not know a private team
// exists gets the same answer as for an address nobody has.
func TestWhoMayDoWhat(t *testing.T) {
	h := newHarness(t)
	owner := h.account("owner")
	people := map[string]actor.Actor{
		"visitor": {}, "outsider": h.account("outsider"), "viewer": h.account("viewer"),
		"editor": h.account("editor"), "admin": h.account("admin-1"), "owner": owner,
	}
	const ok = apperr.Kind(0)
	const unauthenticated, forbidden, notFound = apperr.Unauthenticated, apperr.Forbidden, apperr.NotFound
	for i, tc := range []struct {
		who                 string
		public              bool
		see, change, delete apperr.Kind
	}{
		{"visitor", false, notFound, unauthenticated, unauthenticated},
		{"outsider", false, notFound, notFound, notFound},
		{"viewer", false, ok, forbidden, forbidden},
		{"editor", false, ok, forbidden, forbidden},
		{"admin", false, ok, ok, forbidden},
		{"owner", false, ok, ok, ok},
		{"visitor", true, ok, unauthenticated, unauthenticated},
		{"outsider", true, ok, forbidden, forbidden},
		{"viewer", true, ok, forbidden, forbidden},
		{"editor", true, ok, forbidden, forbidden},
		{"admin", true, ok, ok, forbidden},
		{"owner", true, ok, ok, ok},
	} {
		slug := fmt.Sprintf("team-%d", i)
		team := h.team(owner, slug)
		for _, role := range []policy.Role{policy.Admin, policy.Editor, policy.Viewer} {
			h.join(people[string(role)], team, role)
		}
		if _, err := h.svc.UpdateTeam(t.Context(), owner, slug, app.TeamChange{Public: &tc.public}); err != nil {
			t.Fatal(err)
		}
		a := people[tc.who]
		about := "changed"
		seen, see := h.svc.Team(t.Context(), a, slug)
		_, change := h.svc.UpdateTeam(t.Context(), a, slug, app.TeamChange{About: &about})
		del := h.svc.DeleteTeam(t.Context(), a, slug)
		for _, r := range []struct {
			what string
			err  error
			want apperr.Kind
		}{{"see", see, tc.see}, {"change", change, tc.change}, {"delete", del, tc.delete}} {
			switch ae := apperr.As(r.err); {
			case r.want == ok && r.err != nil, r.want != ok && (ae == nil || ae.Kind != r.want):
				t.Errorf("%s, public %v, %s: %v; want kind %d", tc.who, tc.public, r.what, r.err, r.want)
			}
		}
		wantRole := policy.Role(tc.who)
		if tc.who == "visitor" || tc.who == "outsider" {
			wantRole = policy.Nobody
		}
		if see == nil && (seen.Role != wantRole || seen.Members != 4) {
			t.Errorf("%s sees %+v, want role %q and 4 members", tc.who, seen, wantRole)
		}
		if see != nil {
			_, unknown := h.svc.Team(t.Context(), a, "nobody-has-this")
			if see.Error() != unknown.Error() || *apperr.As(see) != *apperr.As(unknown) {
				t.Errorf("%s: a private team answers %#v, an unknown one %#v", tc.who, see, unknown)
			}
		}
		if n := h.count("SELECT count(*) FROM spaces.team WHERE space_id = $1 AND about = 'changed'", team.Space); tc.change != ok && n != 0 {
			t.Errorf("%s changed the team anyway", tc.who)
		}
		if n := h.count("SELECT count(*) FROM spaces.space WHERE id = $1", team.Space); (n == 0) != (tc.delete == ok) {
			t.Errorf("%s: %d spaces left after deleting", tc.who, n)
		}
		// Each round owns one team at most, so the limit stays out of the way.
		if tc.delete != ok {
			if err := h.svc.DeleteTeam(t.Context(), owner, slug); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestUpdateTeamChangesOnlyWhatIsSet(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	h.team(kim, "rotfuchs")
	name, tag, about, invite, public := " Rotfüchse ", "rf", "We play\r\nMirage. ", "discord.com/invite/abc123", true
	links := []domain.Link{{Label: "FACEIT", URL: "https://www.faceit.com/x"}, {Label: "Site", URL: "https://example.org"}}
	full, err := h.svc.UpdateTeam(t.Context(), kim, "rotfuchs", app.TeamChange{
		Name: &name, Tag: &tag, About: &about, Links: &links, DiscordInvite: &invite, Public: &public,
	})
	if err != nil {
		t.Fatal(err)
	}
	if full.Name != "Rotfüchse" || full.Tag != "RF" || full.About != "We play\nMirage." || !slices.Equal(full.Links, links) ||
		full.DiscordInvite != "https://discord.gg/abc123" || !full.Public || full.Slug != "rotfuchs" {
		t.Errorf("after the change: %+v", full)
	}

	fewer, none := links[1:], ""
	got, err := h.svc.UpdateTeam(t.Context(), kim, "rotfuchs", app.TeamChange{Links: &fewer, Tag: &none})
	want := full
	want.Links, want.Tag = fewer, ""
	if err != nil || !slices.Equal(got.Links, want.Links) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got, err := h.svc.UpdateTeam(t.Context(), kim, "rotfuchs", app.TeamChange{}); err != nil || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("changing nothing: %+v, %v; want %+v", got, err, want)
	}

	// A change with one bad field changes nothing.
	fine, bad := "Fine", []domain.Link{{Label: "Click", URL: "javascript:alert(1)"}}
	_, err = h.svc.UpdateTeam(t.Context(), kim, "rotfuchs", app.TeamChange{Name: &fine, Links: &bad})
	wantFailure(t, err, apperr.Invalid, "")
	if got, err := h.svc.Team(t.Context(), kim, "rotfuchs"); err != nil || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("after the refusal: %+v, %v; want %+v", got, err, want)
	}
}

func TestAddresses(t *testing.T) {
	h := newHarness(t)
	kim, jo := h.account("kim"), h.account("joey")
	team := h.team(kim, "first")
	h.team(jo, "other")

	wantFailure(t, h.move(kim, "first", "other"), apperr.Conflict, app.CodeSlugTaken)
	wantFailure(t, h.move(kim, "first", "support"), apperr.Invalid, domain.CodeSlugReserved)
	for _, step := range [][2]string{{"first", "second"}, {"second", "third"}, {"first", "fourth"}} { // the last one through an old address
		if err := h.move(kim, step[0], step[1]); err != nil {
			t.Fatalf("%s → %s: %v", step[0], step[1], err)
		}
	}
	for _, slug := range []string{"first", "second", "third", "fourth", "FOURTH"} {
		if got, err := h.svc.Team(t.Context(), kim, slug); err != nil || got.Space != team.Space || got.Slug != "fourth" {
			t.Errorf("%s leads to %+v, %v", slug, got, err)
		}
	}

	// An old address is nobody else's to take.
	wantFailure(t, h.move(jo, "other", "first"), apperr.Conflict, app.CodeSlugTaken)
	_, err := h.svc.CreateTeam(t.Context(), jo, app.NewTeam{Name: "Copycat", Slug: "second"})
	wantFailure(t, err, apperr.Conflict, app.CodeSlugTaken)
	if got, err := h.svc.Team(t.Context(), jo, "other"); err != nil || got.Slug != "other" {
		t.Errorf("the refused move left jo's team at %q, %v", got.Slug, err)
	}

	// The team can have one back, and that uses up none of the others.
	if err := h.move(kim, "fourth", "first"); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"first", "second", "third", "fourth"} {
		if got, err := h.svc.Team(t.Context(), kim, slug); err != nil || got.Slug != "first" {
			t.Errorf("%s leads to %q, %v", slug, got.Slug, err)
		}
	}
	// The fourth old one is the oldest: it stops leading here and is free again.
	if err := h.move(kim, "first", "fifth"); err != nil {
		t.Fatal(err)
	}
	_, err = h.svc.Team(t.Context(), kim, "second")
	wantFailure(t, err, apperr.NotFound, "")
	if err := h.move(jo, "other", "second"); err != nil {
		t.Errorf("taking the freed address: %v", err)
	}
	if n := h.count("SELECT count(*) FROM spaces.team_slug WHERE space_id = $1", team.Space); n != 4 {
		t.Errorf("the team holds %d addresses, want 4", n)
	}
}

func TestDeleteTeam(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	team := h.team(kim, "rotfuchs")
	h.join(h.account("joey"), team, policy.Viewer)
	links := []domain.Link{{Label: "Site", URL: "https://example.org"}}
	if _, err := h.svc.UpdateTeam(t.Context(), kim, "rotfuchs", app.TeamChange{Links: &links}); err != nil {
		t.Fatal(err)
	}

	if _, err := h.svc.UpdateDetails(t.Context(), kim, "rotfuchs", app.DetailsChange{Voice: ptr("ts.example.com")}); err != nil {
		t.Fatal(err)
	}

	h.now = h.now.Add(actor.RecentSignIn + time.Second)
	wantFailure(t, h.svc.DeleteTeam(t.Context(), kim, "rotfuchs"), apperr.Forbidden, actor.CodeSignInAgain)
	if _, err := h.svc.Team(t.Context(), kim, "rotfuchs"); err != nil {
		t.Fatalf("after the refusal: %v", err)
	}

	kim.SignedInAt = h.now
	if err := h.svc.DeleteTeam(t.Context(), kim, "rotfuchs"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"team", "team_link", "team_slug", "team_secret", "roster_place"} {
		if n := h.count("SELECT count(*) FROM spaces." + table); n != 0 {
			t.Errorf("%d rows left in %s", n, table)
		}
	}
	if n := h.count("SELECT count(*) FROM spaces.member"); n != 2 {
		t.Errorf("%d memberships left, want the 2 of the personal spaces", n)
	}
	var payload json.RawMessage
	if err := h.pool.QueryRow(t.Context(), "SELECT payload FROM events.outbox WHERE type = $1", app.TeamDeletedEvent).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var e app.TeamDeleted
	if err := json.Unmarshal(payload, &e); err != nil || e.SpaceID != team.Space {
		t.Errorf("event %s, %v; want space %s", payload, err, team.Space)
	}
	h.team(kim, "rotfuchs") // the address is free
}

// slowCount pauses after counting, so that two creations overlap unless the lock keeps them apart.
type slowCount struct{ app.Store }

func (s slowCount) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.Store.InTx(ctx, func(st app.Store) error { return fn(slowCount{st}) })
}

func (s slowCount) CountOwnedTeams(ctx context.Context, account uuid.UUID) (int, error) {
	n, err := s.Store.CountOwnedTeams(ctx, account)
	if n == domain.OwnedTeamsMax-1 {
		time.Sleep(300 * time.Millisecond)
	}
	return n, err
}

func TestTheLimitOfOwnedTeams(t *testing.T) {
	h := newHarnessWith(t, func(s app.Store) app.Store { return slowCount{s} })
	kim, jo := h.account("kim"), h.account("joey")
	for i := range domain.OwnedTeamsMax - 1 {
		h.team(kim, fmt.Sprintf("kim-%d", i))
	}
	h.join(kim, h.team(jo, "joeys"), policy.Admin) // someone else's team doesn't count

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = h.svc.CreateTeam(t.Context(), kim, app.NewTeam{Name: "Last", Slug: fmt.Sprintf("last-%d", i)})
		})
	}
	wg.Wait()
	refused := errors.Join(errs...)
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("two creations at once with room for one: %v and %v", errs[0], errs[1])
	}
	if !strings.Contains(refused.Error(), "10 teams") {
		t.Errorf("refused with %v", refused)
	}
	_, err := h.svc.CreateTeam(t.Context(), kim, app.NewTeam{Name: "One more", Slug: "one-more"})
	wantFailure(t, err, apperr.Conflict, app.CodeTooManyTeams)
	h.team(jo, "joeys-second")
}
