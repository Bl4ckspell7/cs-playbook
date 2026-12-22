package app_test

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// people is everything about who is in a team or can get in, to see whether something changed.
func (h *harness) people(team app.Team) (all string) {
	h.t.Helper()
	err := h.pool.QueryRow(h.t.Context(), `
		SELECT concat_ws(' | ',
			(SELECT string_agg(account_id || ' ' || role, ', ' ORDER BY account_id) FROM spaces.member WHERE space_id = $1),
			(SELECT string_agg(id || ' ' || uses, ', ' ORDER BY id) FROM spaces.invite WHERE space_id = $1),
			(SELECT string_agg(account_id::text, ', ' ORDER BY account_id) FROM spaces.join_request WHERE space_id = $1))`,
		team.Space).Scan(&all)
	if err != nil {
		h.t.Fatal(err)
	}
	return all
}

func (h *harness) role(a actor.Actor, team app.Team) policy.Role {
	h.t.Helper()
	role, err := h.svc.Access(h.t.Context(), a, team.Space)
	if err != nil {
		h.t.Fatal(err)
	}
	return role
}

// change sets the switches of a team's page.
func (h *harness) change(a actor.Actor, slug string, c app.TeamChange) {
	h.t.Helper()
	if _, err := h.svc.UpdateTeam(h.t.Context(), a, slug, c); err != nil {
		h.t.Fatal(err)
	}
}

func kindOf(err error) apperr.Kind {
	if err == nil {
		return 0
	}
	if ae := apperr.As(err); ae != nil {
		return ae.Kind
	}
	return -1 // an internal one
}

// Every operation on a team's people, by everyone who could try it, on a private and a public team.
func TestWhoMayManagePeople(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	who := map[string]actor.Actor{
		"visitor": {}, "outsider": h.account("outsider"), "viewer": h.account("viewer"),
		"editor": h.account("editor"), "admin": h.account("admin-1"), "owner": h.account("owner"),
	}
	// The ones it is done to: two of each role, and two who ask to join.
	viewers := []actor.Actor{h.account("viewer-1"), h.account("viewer-2"), h.account("viewer-3")}
	admins := []actor.Actor{h.account("admin-2"), h.account("admin-3")}
	asking := []actor.Actor{h.account("asking-1"), h.account("asking-2")}
	var invite uuid.UUID // of the team at hand

	type needs int
	const (
		see needs = iota
		manage
		own
	)
	ops := []struct {
		name  string
		needs needs
		reads bool
		do    func(a actor.Actor, slug string) error
	}{
		{"see the members", see, true, func(a actor.Actor, slug string) error {
			_, err := h.svc.Members(ctx, a, slug)
			return err
		}},
		{"see the invites", manage, true, func(a actor.Actor, slug string) error {
			_, err := h.svc.Invites(ctx, a, slug)
			return err
		}},
		{"see the requests", manage, true, func(a actor.Actor, slug string) error {
			_, err := h.svc.JoinRequests(ctx, a, slug)
			return err
		}},
		{"make a viewer an editor", manage, false, func(a actor.Actor, slug string) error {
			return h.svc.SetRole(ctx, a, slug, viewers[0].AccountID, policy.Editor)
		}},
		{"make a viewer an admin", own, false, func(a actor.Actor, slug string) error {
			return h.svc.SetRole(ctx, a, slug, viewers[1].AccountID, policy.Admin)
		}},
		{"make an admin a viewer", own, false, func(a actor.Actor, slug string) error {
			return h.svc.SetRole(ctx, a, slug, admins[0].AccountID, policy.Viewer)
		}},
		{"remove a viewer", manage, false, func(a actor.Actor, slug string) error {
			return h.svc.RemoveMember(ctx, a, slug, viewers[2].AccountID)
		}},
		{"remove an admin", own, false, func(a actor.Actor, slug string) error {
			return h.svc.RemoveMember(ctx, a, slug, admins[1].AccountID)
		}},
		{"invite", manage, false, func(a actor.Actor, slug string) error {
			_, err := h.svc.CreateInvite(ctx, a, slug, app.InviteRequest{Role: policy.Viewer})
			return err
		}},
		{"end an invite", manage, false, func(a actor.Actor, slug string) error { return h.svc.EndInvite(ctx, a, slug, invite) }},
		{"accept a request", manage, false, func(a actor.Actor, slug string) error {
			return h.svc.AcceptJoinRequest(ctx, a, slug, asking[0].AccountID, policy.Editor)
		}},
		{"decline a request", manage, false, func(a actor.Actor, slug string) error {
			return h.svc.DropJoinRequest(ctx, a, slug, asking[1].AccountID)
		}},
		{"hand over", own, false, func(a actor.Actor, slug string) error {
			return h.svc.HandOver(ctx, a, slug, viewers[0].AccountID)
		}},
	}
	want := func(name string, n needs, public bool) apperr.Kind {
		hidden := apperr.Kind(0)
		if !public {
			hidden = apperr.NotFound
		}
		switch {
		case name == "owner", n == see && name != "visitor" && name != "outsider", n == manage && name == "admin":
			return 0
		case n == see:
			return hidden
		case name == "visitor":
			return apperr.Unauthenticated
		case name == "outsider" && !public:
			return apperr.NotFound
		default:
			return apperr.Forbidden
		}
	}

	round := 0
	for name, a := range who {
		for _, public := range []bool{false, true} {
			round++
			slug := fmt.Sprintf("team-%d", round)
			team := h.team(who["owner"], slug)
			for _, m := range slices.Concat(viewers, []actor.Actor{who["viewer"]}) {
				h.join(m, team, policy.Viewer)
			}
			for _, m := range slices.Concat(admins, []actor.Actor{who["admin"]}) {
				h.join(m, team, policy.Admin)
			}
			h.join(who["editor"], team, policy.Editor)
			h.change(who["owner"], slug, app.TeamChange{Public: &public})
			for _, m := range asking { // in the private team as well, which can't have any on its own
				_, err := h.pool.Exec(ctx, "INSERT INTO spaces.join_request VALUES ($1, $2, $3)", team.Space, m.AccountID, h.now)
				if err != nil {
					t.Fatal(err)
				}
			}
			created, err := h.svc.CreateInvite(ctx, who["owner"], slug, app.InviteRequest{Role: policy.Viewer})
			if err != nil {
				t.Fatal(err)
			}
			invite = created.Invite.ID

			for _, op := range ops {
				before := h.people(team)
				err := op.do(a, slug)
				allowed := want(name, op.needs, public)
				if got := kindOf(err); got != allowed {
					t.Errorf("%s, public %v, %s: %v; want kind %d", name, public, op.name, err, allowed)
				}
				if changed := h.people(team) != before; changed != (allowed == 0 && !op.reads) {
					t.Errorf("%s, public %v, %s: changed %v", name, public, op.name, changed)
				}
				if allowed == apperr.NotFound {
					if unknown := op.do(a, "nobody-has-this"); err == nil || unknown == nil || *apperr.As(err) != *apperr.As(unknown) {
						t.Errorf("%s, %s: a private team answers %#v, an unknown one %#v", name, op.name, err, unknown)
					}
				}
			}
			if _, err := h.pool.Exec(ctx, "DELETE FROM spaces.space WHERE id = $1", team.Space); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestMembers(t *testing.T) {
	h := newHarness(t)
	kim, zoe, ann, tom, bob := h.account("kim"), h.account("zoe"), h.account("ann"), h.account("tom"), h.account("bob")
	team := h.team(zoe, "rotfuchs")
	h.join(kim, team, policy.Viewer)
	h.join(ann, team, policy.Editor)
	h.join(bob, team, policy.Viewer)
	if _, err := h.pool.Exec(t.Context(), "UPDATE identity.account SET display_name = 'Älter' WHERE username = 'kim'"); err != nil {
		t.Fatal(err)
	}

	got, err := h.svc.Members(t.Context(), bob, "rotfuchs")
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, m := range got {
		if m.Account == uuid.Nil || m.JoinedAt.IsZero() {
			t.Errorf("a member sees %+v", m)
		}
		list = append(list, fmt.Sprintf("%s @%s %s", m.DisplayName, m.Username, m.Role))
	}
	if want := []string{"zoe @zoe owner", "ann @ann editor", "bob @bob viewer", "Älter @kim viewer"}; !slices.Equal(list, want) {
		t.Errorf("a member sees %q, want %q", list, want)
	}

	// Everyone else reads names, in an order that gives no role away.
	public := true
	h.change(zoe, "rotfuchs", app.TeamChange{Public: &public})
	for name, a := range map[string]actor.Actor{"an outsider": tom, "a visitor": {}} {
		got, err := h.svc.Members(t.Context(), a, "rotfuchs")
		want := []app.Member{{DisplayName: "ann"}, {DisplayName: "bob"}, {DisplayName: "zoe"}, {DisplayName: "Älter"}}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s sees %+v, %v; want %+v", name, got, err, want)
		}
	}
}

func TestSetRoleAndRemoveNeedAMember(t *testing.T) {
	h := newHarness(t)
	kim, jo := h.account("kim"), h.account("joey")
	h.team(kim, "rotfuchs")
	wantFailure(t, h.svc.SetRole(t.Context(), kim, "rotfuchs", jo.AccountID, policy.Editor), apperr.NotFound, "")
	wantFailure(t, h.svc.RemoveMember(t.Context(), kim, "rotfuchs", jo.AccountID), apperr.NotFound, "")
	// The owner's own role isn't one to change, nor is ownership one to give.
	wantFailure(t, h.svc.SetRole(t.Context(), kim, "rotfuchs", kim.AccountID, policy.Viewer), apperr.Forbidden, "")
	h.join(jo, h.mustTeam(kim, "rotfuchs"), policy.Viewer)
	wantFailure(t, h.svc.SetRole(t.Context(), kim, "rotfuchs", jo.AccountID, policy.Owner), apperr.Forbidden, "")
}

func (h *harness) mustTeam(a actor.Actor, slug string) app.Team {
	h.t.Helper()
	t, err := h.svc.Team(h.t.Context(), a, slug)
	if err != nil {
		h.t.Fatal(err)
	}
	return t
}

func TestLeaving(t *testing.T) {
	h := newHarness(t)
	kim, jo, sam := h.account("kim"), h.account("joey"), h.account("sam")
	team := h.team(kim, "rotfuchs")
	h.join(jo, team, policy.Admin)
	leave := func(a actor.Actor) error { return h.svc.RemoveMember(t.Context(), a, "rotfuchs", a.AccountID) }

	wantFailure(t, leave(kim), apperr.Conflict, app.CodeOwnerStays)
	wantFailure(t, leave(sam), apperr.NotFound, "") // a private team, which isn't there for sam
	if err := leave(jo); err != nil {
		t.Fatal(err)
	}
	if role := h.role(jo, team); role != policy.Nobody {
		t.Errorf("after leaving: %q", role)
	}
	wantFailure(t, leave(jo), apperr.NotFound, "")
	public := true
	h.change(kim, "rotfuchs", app.TeamChange{Public: &public})
	wantFailure(t, leave(jo), apperr.NotFound, "")
	wantFailure(t, leave(actor.Actor{}), apperr.Unauthenticated, "")

	// Leaving isn't being removed: an invite from before still works.
	code := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	for range 2 {
		if _, err := h.svc.Join(t.Context(), jo, code); err != nil {
			t.Fatal(err)
		}
		if err := leave(jo); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHandOver(t *testing.T) {
	h := newHarness(t)
	kim, jo, sam := h.account("kim"), h.account("joey"), h.account("sam")
	team := h.team(kim, "rotfuchs")
	h.join(jo, team, policy.Viewer)
	hand := func(from, to actor.Actor) error { return h.svc.HandOver(t.Context(), from, "rotfuchs", to.AccountID) }

	wantFailure(t, hand(kim, sam), apperr.NotFound, "") // not in the team
	wantFailure(t, hand(kim, kim), apperr.Invalid, "")
	h.now = h.now.Add(actor.RecentSignIn + time.Second)
	wantFailure(t, hand(kim, jo), apperr.Forbidden, actor.CodeSignInAgain)
	if role := h.role(kim, team); role != policy.Owner {
		t.Errorf("after the refusals kim is %q", role)
	}
	kim.SignedInAt, jo.SignedInAt = h.now, h.now
	if err := hand(kim, jo); err != nil {
		t.Fatal(err)
	}
	if a, b := h.role(kim, team), h.role(jo, team); a != policy.Admin || b != policy.Owner {
		t.Errorf("handed over: kim %q, joey %q", a, b)
	}
	wantFailure(t, hand(kim, jo), apperr.Forbidden, "") // no longer kim's to give

	// Someone who owns as many teams as they can takes no more.
	for i := range domain.OwnedTeamsMax {
		h.team(kim, fmt.Sprintf("kims-%d", i))
	}
	wantFailure(t, hand(jo, kim), apperr.Conflict, app.CodeTooManyTeams)
	if role := h.role(jo, team); role != policy.Owner {
		t.Errorf("after the refusal joey is %q", role)
	}
}

// slowRole pauses after reading a role in a transaction, so that two changes overlap unless the lock on
// the team keeps them apart.
type slowRole struct {
	app.Store
	inTx bool
}

func (s slowRole) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.Store.InTx(ctx, func(st app.Store) error { return fn(slowRole{st, true}) })
}

func (s slowRole) Role(ctx context.Context, space, account uuid.UUID) (policy.Role, error) {
	role, err := s.Store.Role(ctx, space, account)
	if s.inTx {
		time.Sleep(100 * time.Millisecond)
	}
	return role, err
}

func (h *harness) owners(team app.Team) int {
	h.t.Helper()
	return h.count("SELECT count(*) FROM spaces.member WHERE space_id = $1 AND role = 'owner'", team.Space)
}

func TestHandingOverTakesTurns(t *testing.T) {
	h := newHarnessWith(t, func(s app.Store) app.Store { return slowRole{Store: s} })
	kim, jo, sam := h.account("kim"), h.account("joey"), h.account("sam")
	atOnce := func(fns ...func() error) []error {
		errs := make([]error, len(fns))
		var wg sync.WaitGroup
		for i, fn := range fns {
			wg.Go(func() { errs[i] = fn() })
		}
		wg.Wait()
		return errs
	}

	team := h.team(kim, "twice")
	h.join(jo, team, policy.Editor)
	h.join(sam, team, policy.Editor)
	errs := atOnce(
		func() error { return h.svc.HandOver(t.Context(), kim, "twice", jo.AccountID) },
		func() error { return h.svc.HandOver(t.Context(), kim, "twice", sam.AccountID) },
	)
	slices.SortFunc(errs, func(a, b error) int { return int(kindOf(a)) - int(kindOf(b)) })
	if kindOf(errs[0]) != 0 || kindOf(errs[1]) != apperr.Forbidden || h.owners(team) != 1 {
		t.Errorf("two handovers at once: %v; %d owners", errs, h.owners(team))
	}

	// The new owner leaves at the same moment: one of the two is too late.
	team = h.team(kim, "leaving")
	h.join(jo, team, policy.Editor)
	errs = atOnce(
		func() error { return h.svc.HandOver(t.Context(), kim, "leaving", jo.AccountID) },
		func() error { return h.svc.RemoveMember(t.Context(), jo, "leaving", jo.AccountID) },
	)
	handed, left := kindOf(errs[0]), kindOf(errs[1])
	if (handed != 0 || left != apperr.Conflict) && (handed != apperr.NotFound || left != 0) || h.owners(team) != 1 {
		t.Errorf("handing over to someone who leaves: %v; %d owners", errs, h.owners(team))
	}
}

func TestHandingOverCountsATeamBeingCreated(t *testing.T) {
	h := newHarnessWith(t, func(s app.Store) app.Store { return slowCount{s} })
	kim, jo := h.account("kim"), h.account("joey")
	h.join(jo, h.team(kim, "rotfuchs"), policy.Editor)
	for i := range domain.OwnedTeamsMax - 1 {
		h.team(jo, fmt.Sprintf("joeys-%d", i))
	}
	var wg sync.WaitGroup
	var created, handed error
	wg.Go(func() { _, created = h.svc.CreateTeam(t.Context(), jo, app.NewTeam{Name: "Last", Slug: "last"}) })
	wg.Go(func() { handed = h.svc.HandOver(t.Context(), kim, "rotfuchs", jo.AccountID) })
	wg.Wait()
	if (created == nil) == (handed == nil) {
		t.Errorf("room for one more team: creating %v, handing over %v", created, handed)
	}
}
