package app_test

import (
	"context"
	"strings"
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

// invite makes an invite and returns its code. A second passes: what happens next is later.
func (h *harness) invite(a actor.Actor, slug string, in app.InviteRequest) string {
	h.t.Helper()
	created, err := h.svc.CreateInvite(h.t.Context(), a, slug, in)
	if err != nil {
		h.t.Fatal(err)
	}
	code, ok := strings.CutPrefix(created.URL, publicURL+"/teams/join#")
	if !ok || code == "" {
		h.t.Fatalf("the link is %q", created.URL)
	}
	h.now = h.now.Add(time.Second)
	return code
}

func ptr[T any](v T) *T { return &v }

func TestJoining(t *testing.T) {
	h := newHarness(t)
	kim, jo, sam, tom := h.account("kim"), h.account("joey"), h.account("sam"), h.account("tom")
	team := h.team(kim, "rotfuchs")
	code := h.invite(kim, "rotfuchs", app.InviteRequest{Note: " For the subs ", Role: policy.Editor, Days: ptr(7), MaxUses: ptr(2)})
	if n := h.count("SELECT count(*) FROM spaces.invite WHERE code_hash = sha256($1::text::bytea)", code); n != 1 {
		t.Error("the code isn't stored as its SHA-256")
	}

	// Whoever has the link learns which team it is, though it is private.
	found, err := h.svc.CheckInvite(t.Context(), code)
	if err != nil || found.Team.Name != team.Name || found.Invite.Role != policy.Editor || found.Invite.ExpiresAt == nil {
		t.Errorf("the invite leads to %+v, %v", found, err)
	}
	_, err = h.svc.Join(t.Context(), actor.Actor{}, code)
	wantFailure(t, err, apperr.Unauthenticated, "")

	uses := func() int {
		t.Helper()
		list, err := h.svc.Invites(t.Context(), kim, "rotfuchs")
		if err != nil || len(list) != 1 || list[0].Note != "For the subs" || list[0].CreatedByUsername != "kim" {
			t.Fatalf("the invites %+v, %v", list, err)
		}
		return list[0].Uses
	}
	for range 2 { // the second time jo is in already
		got, err := h.svc.Join(t.Context(), jo, code)
		if err != nil || got.Space != team.Space || got.Role != policy.Editor || got.Members != 2 {
			t.Errorf("joined %+v, %v", got, err)
		}
		if n := uses(); n != 1 {
			t.Errorf("%d uses, want 1", n)
		}
	}
	// The owner keeps the role, whatever the invite says.
	if got, err := h.svc.Join(t.Context(), kim, code); err != nil || got.Role != policy.Owner || uses() != 1 {
		t.Errorf("the owner joined: %+v, %v", got, err)
	}

	if _, err := h.svc.Join(t.Context(), sam, code); err != nil {
		t.Fatal(err)
	}
	_, err = h.svc.Join(t.Context(), tom, code) // used up
	wantFailure(t, err, apperr.Gone, "")
	_, err = h.svc.CheckInvite(t.Context(), code)
	wantFailure(t, err, apperr.Gone, "")
	if list, err := h.svc.Invites(t.Context(), kim, "rotfuchs"); err != nil || len(list) != 0 {
		t.Errorf("a used-up invite is listed: %+v, %v", list, err)
	}
	if role := h.role(tom, team); role != policy.Nobody {
		t.Errorf("tom is %q", role)
	}
}

func TestInvitesThatStopWorking(t *testing.T) {
	h := newHarness(t)
	kim, jo := h.account("kim"), h.account("joey")
	h.team(kim, "rotfuchs")
	refused := func(what, code string) {
		t.Helper()
		if _, err := h.svc.Join(t.Context(), jo, code); kindOf(err) != apperr.Gone {
			t.Errorf("%s: joining: %v", what, err)
		}
		if _, err := h.svc.CheckInvite(t.Context(), code); kindOf(err) != apperr.Gone {
			t.Errorf("%s: checking: %v", what, err)
		}
	}
	refused("unknown", "no-such-code")

	forGood := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	aDay := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer, Days: ptr(1)})
	h.now = h.now.Add(24*time.Hour - 2*time.Second)
	if _, err := h.svc.CheckInvite(t.Context(), aDay); err != nil {
		t.Errorf("just before it expires: %v", err)
	}
	h.now = h.now.Add(time.Second)
	refused("expired", aDay)

	h.now = h.now.AddDate(5, 0, 0)
	list, err := h.svc.Invites(t.Context(), kim, "rotfuchs")
	if err != nil || len(list) != 1 || list[0].ExpiresAt != nil || list[0].MaxUses != nil {
		t.Fatalf("the invites %+v, %v; want the one without an end", list, err)
	}
	if err := h.svc.EndInvite(t.Context(), kim, "rotfuchs", list[0].ID); err != nil {
		t.Fatal(err)
	}
	refused("ended", forGood)
	wantFailure(t, h.svc.EndInvite(t.Context(), kim, "rotfuchs", list[0].ID), apperr.NotFound, "")

	// Another team's invite isn't this team's to end.
	h.team(jo, "other")
	theirs := h.invite(jo, "other", app.InviteRequest{Role: policy.Viewer})
	found, err := h.svc.CheckInvite(t.Context(), theirs)
	if err != nil {
		t.Fatal(err)
	}
	wantFailure(t, h.svc.EndInvite(t.Context(), kim, "rotfuchs", found.Invite.ID), apperr.NotFound, "")
	jo.SignedInAt = h.now
	if err := h.svc.DeleteTeam(t.Context(), jo, "other"); err != nil {
		t.Fatal(err)
	}
	refused("of a deleted team", theirs)
}

func TestInviteRules(t *testing.T) {
	h := newHarness(t)
	kim := h.account("kim")
	h.team(kim, "rotfuchs")
	for name, in := range map[string]app.InviteRequest{
		"admin":     {Role: policy.Admin},
		"owner":     {Role: policy.Owner},
		"no role":   {},
		"days":      {Role: policy.Viewer, Days: ptr(2)},
		"uses":      {Role: policy.Viewer, MaxUses: ptr(0)},
		"long note": {Role: policy.Viewer, Note: strings.Repeat("x", 81)},
	} {
		if _, err := h.svc.CreateInvite(t.Context(), kim, "rotfuchs", in); kindOf(err) != apperr.Invalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer, Days: ptr(1)})
	for range domain.OpenInvitesMax - 1 {
		h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	}
	_, err := h.svc.CreateInvite(t.Context(), kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	wantFailure(t, err, apperr.Conflict, app.CodeTooManyInvites)
	h.now = h.now.Add(24 * time.Hour) // the first one's place is free, and its row gone
	h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	if n := h.count("SELECT count(*) FROM spaces.invite"); n != domain.OpenInvitesMax {
		t.Errorf("%d invites stored, want %d", n, domain.OpenInvitesMax)
	}
}

// Whoever may not invite any more doesn't keep a link that brings people in.
func TestInvitesEndWithTheirMakersRights(t *testing.T) {
	h := newHarness(t)
	kim, sam := h.account("kim"), h.account("sam")
	team := h.team(kim, "rotfuchs")
	for i, tc := range []struct {
		what  string
		do    func(admin actor.Actor) error
		works bool
	}{
		{"demoted", func(a actor.Actor) error {
			return h.svc.SetRole(t.Context(), kim, "rotfuchs", a.AccountID, policy.Editor)
		}, false},
		{"removed", func(a actor.Actor) error { return h.svc.RemoveMember(t.Context(), kim, "rotfuchs", a.AccountID) }, false},
		{"left", func(a actor.Actor) error { return h.svc.RemoveMember(t.Context(), a, "rotfuchs", a.AccountID) }, false},
		{"still an admin", func(a actor.Actor) error {
			return h.svc.SetRole(t.Context(), kim, "rotfuchs", a.AccountID, policy.Admin)
		}, true},
	} {
		admin := h.account("admin-" + string(rune('a'+i)))
		h.join(admin, team, policy.Admin)
		theirs := h.invite(admin, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
		kims := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
		if err := tc.do(admin); err != nil {
			t.Fatal(err)
		}
		if _, err := h.svc.CheckInvite(t.Context(), theirs); (err == nil) != tc.works {
			t.Errorf("%s: their invite: %v", tc.what, err)
		}
		if _, err := h.svc.CheckInvite(t.Context(), kims); err != nil {
			t.Errorf("%s: the owner's invite: %v", tc.what, err)
		}
	}
	// The old owner is an admin and still invites.
	kims := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	h.join(sam, team, policy.Viewer)
	kim.SignedInAt = h.now
	if err := h.svc.HandOver(t.Context(), kim, "rotfuchs", sam.AccountID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.CheckInvite(t.Context(), kims); err != nil {
		t.Errorf("handed over: %v", err)
	}
}

func TestSomeoneRemovedNeedsANewInvite(t *testing.T) {
	h := newHarness(t)
	kim, jo := h.account("kim"), h.account("joey")
	team := h.team(kim, "rotfuchs")
	old := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	remove := func() {
		t.Helper()
		if err := h.svc.RemoveMember(t.Context(), kim, "rotfuchs", jo.AccountID); err != nil {
			t.Fatal(err)
		}
		h.now = h.now.Add(time.Second)
	}
	if _, err := h.svc.Join(t.Context(), jo, old); err != nil {
		t.Fatal(err)
	}
	remove()
	before := h.people(team)
	_, err := h.svc.Join(t.Context(), jo, old)
	wantFailure(t, err, apperr.Forbidden, app.CodeRemoved)
	if h.people(team) != before {
		t.Error("the refused invite was used, or joey is back")
	}
	if _, err := h.svc.Join(t.Context(), h.account("sam"), old); err != nil {
		t.Errorf("the old invite for someone else: %v", err)
	}
	if _, err := h.svc.Join(t.Context(), jo, h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Editor})); err != nil {
		t.Errorf("a new invite: %v", err)
	}
	// Removed a second time, the second invite is an old one, too.
	second := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})
	remove()
	_, err = h.svc.Join(t.Context(), jo, second)
	wantFailure(t, err, apperr.Forbidden, app.CodeRemoved)
	// Accepting a request is the team's word as well.
	h.change(kim, "rotfuchs", app.TeamChange{Public: ptr(true), AcceptsRequests: ptr(true)})
	if err := h.svc.AskToJoin(t.Context(), jo, "rotfuchs"); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.AcceptJoinRequest(t.Context(), kim, "rotfuchs", jo.AccountID, policy.Viewer); err != nil {
		t.Fatal(err)
	}
	if role := h.role(jo, team); role != policy.Viewer {
		t.Errorf("accepted, joey is %q", role)
	}
}

// slowInvite pauses after reading an invite in a transaction, so that two people overlap unless the
// lock on the team keeps them apart.
type slowInvite struct {
	app.Store
	inTx bool
}

func (s slowInvite) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.Store.InTx(ctx, func(st app.Store) error { return fn(slowInvite{st, true}) })
}

func (s slowInvite) InviteByCode(ctx context.Context, hash []byte) (app.Invite, error) {
	i, err := s.Store.InviteByCode(ctx, hash)
	if s.inTx {
		time.Sleep(200 * time.Millisecond)
	}
	return i, err
}

func TestAOneUseInviteLetsOnePersonIn(t *testing.T) {
	h := newHarnessWith(t, func(s app.Store) app.Store { return slowInvite{Store: s} })
	kim := h.account("kim")
	people := []actor.Actor{h.account("joey"), h.account("sam")}
	team := h.team(kim, "rotfuchs")
	code := h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer, MaxUses: ptr(1)})
	errs := make([]error, len(people))
	var wg sync.WaitGroup
	for i, a := range people {
		wg.Go(func() { _, errs[i] = h.svc.Join(t.Context(), a, code) })
	}
	wg.Wait()
	if kinds := [2]apperr.Kind{kindOf(errs[0]), kindOf(errs[1])}; kinds != [2]apperr.Kind{0, apperr.Gone} && kinds != [2]apperr.Kind{apperr.Gone, 0} {
		t.Errorf("two people at once: %v", errs)
	}
	if n := h.count("SELECT count(*) FROM spaces.member WHERE space_id = $1", team.Space); n != 2 {
		t.Errorf("%d members, want 2", n)
	}
}

func TestJoinRequests(t *testing.T) {
	h := newHarness(t)
	kim, jo, sam := h.account("kim"), h.account("joey"), h.account("sam")
	team := h.team(kim, "rotfuchs")
	ask := func(a actor.Actor) error {
		h.now = h.now.Add(time.Minute)
		return h.svc.AskToJoin(t.Context(), a, "rotfuchs")
	}
	open := func() (who []string) {
		t.Helper()
		list, err := h.svc.JoinRequests(t.Context(), kim, "rotfuchs")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range list {
			who = append(who, r.Username)
		}
		if n := h.mustTeam(kim, "rotfuchs").OpenRequests; n != len(list) {
			t.Errorf("the team counts %d requests, the list has %d", n, len(list))
		}
		return who
	}
	expect := func(want ...string) {
		t.Helper()
		if got := open(); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("open requests %q, want %q", got, want)
		}
	}

	h.change(kim, "rotfuchs", app.TeamChange{AcceptsRequests: ptr(true)})
	wantFailure(t, ask(jo), apperr.NotFound, "") // the switch alone doesn't show a private team
	h.change(kim, "rotfuchs", app.TeamChange{Public: ptr(true), AcceptsRequests: ptr(false)})
	wantFailure(t, ask(jo), apperr.Conflict, "")
	wantFailure(t, ask(actor.Actor{}), apperr.Unauthenticated, "")
	h.change(kim, "rotfuchs", app.TeamChange{AcceptsRequests: ptr(true)})
	for _, a := range []actor.Actor{jo, sam, jo, kim} { // jo twice, kim from inside
		if err := ask(a); err != nil {
			t.Fatal(err)
		}
	}
	expect("joey", "sam")
	if got := h.mustTeam(jo, "rotfuchs"); !got.Requested || got.Role != policy.Nobody {
		t.Errorf("joey sees %+v", got)
	}

	// Turning them off keeps the open ones; joey's own to take back.
	h.change(kim, "rotfuchs", app.TeamChange{AcceptsRequests: ptr(false)})
	expect("joey", "sam")
	wantFailure(t, h.svc.DropJoinRequest(t.Context(), jo, "rotfuchs", sam.AccountID), apperr.Forbidden, "")
	if err := h.svc.DropJoinRequest(t.Context(), jo, "rotfuchs", jo.AccountID); err != nil {
		t.Fatal(err)
	}
	expect("sam")
	if h.mustTeam(jo, "rotfuchs").Requested {
		t.Error("joey still waits")
	}
	h.change(kim, "rotfuchs", app.TeamChange{AcceptsRequests: ptr(true)})

	// Declined, then asked again and accepted.
	if err := h.svc.DropJoinRequest(t.Context(), kim, "rotfuchs", sam.AccountID); err != nil {
		t.Fatal(err)
	}
	expect()
	wantFailure(t, h.svc.AcceptJoinRequest(t.Context(), kim, "rotfuchs", sam.AccountID, policy.Viewer), apperr.NotFound, "")
	if err := ask(sam); err != nil {
		t.Fatal(err)
	}
	wantFailure(t, h.svc.AcceptJoinRequest(t.Context(), kim, "rotfuchs", sam.AccountID, policy.Admin), apperr.Invalid, "")
	if err := h.svc.AcceptJoinRequest(t.Context(), kim, "rotfuchs", sam.AccountID, policy.Editor); err != nil {
		t.Fatal(err)
	}
	expect()
	if role := h.role(sam, team); role != policy.Editor {
		t.Errorf("sam is %q", role)
	}

	// Turning private drops them: whoever asked couldn't take the request back any more.
	if err := ask(jo); err != nil {
		t.Fatal(err)
	}
	h.change(kim, "rotfuchs", app.TeamChange{Public: ptr(false)})
	expect()
	h.change(kim, "rotfuchs", app.TeamChange{Public: ptr(true)})
	if h.mustTeam(jo, "rotfuchs").Requested {
		t.Error("joey's request is back")
	}

	// Joining by invite settles the request.
	if err := ask(jo); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(t.Context(), jo, h.invite(kim, "rotfuchs", app.InviteRequest{Role: policy.Viewer})); err != nil {
		t.Fatal(err)
	}
	expect()
	wantFailure(t, h.svc.AcceptJoinRequest(t.Context(), kim, "rotfuchs", jo.AccountID, policy.Editor), apperr.NotFound, "")
	if role := h.role(jo, team); role != policy.Viewer {
		t.Errorf("joey is %q", role)
	}
	wantFailure(t, h.svc.DropJoinRequest(t.Context(), kim, "rotfuchs", uuid.New()), apperr.NotFound, "")
}
