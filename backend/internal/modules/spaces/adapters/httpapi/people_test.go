package httpapi_test

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// team has b create a team, which is then public and takes requests if open.
func (b *browser) team(slug string, open bool) {
	b.s.t.Helper()
	expect(b.s.t, b.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Team " + slug, Slug: slug}), http.StatusCreated, "")
	if open {
		expect(b.s.t, b.do(http.MethodPatch, "/api/v1/teams/"+slug,
			apigen.TeamChange{Public: ptr(true), AcceptsRequests: ptr(true)}), http.StatusOK, "")
	}
}

func (b *browser) id() uuid.UUID {
	b.s.t.Helper()
	return get[apigen.Account](b, "/api/v1/me").Id
}

// invite has b make an invite to its team and returns the code.
func (b *browser) invite(slug string, in apigen.TeamInviteRequest) string {
	b.s.t.Helper()
	rec := b.do(http.MethodPost, "/api/v1/teams/"+slug+"/invites", in)
	expect(b.s.t, rec, http.StatusCreated, "")
	code, ok := strings.CutPrefix(decode[apigen.CreatedTeamInvite](b.s.t, rec).Url, origin+"/teams/join#")
	if !ok {
		b.s.t.Fatalf("created %s", rec.Body)
	}
	return code
}

// check and join send an invite's code.
func (b *browser) check(code string) *httptest.ResponseRecorder {
	b.s.t.Helper()
	return b.do(http.MethodPost, "/api/v1/team-invites/check", apigen.TeamInviteCode{Code: code})
}

func (b *browser) join(code string) *httptest.ResponseRecorder {
	b.s.t.Helper()
	return b.do(http.MethodPost, "/api/v1/team-invites/join", apigen.TeamInviteCode{Code: code})
}

func TestJoiningByInvite(t *testing.T) {
	s := newSite(t)
	boss, kim := s.people()
	visitor := s.browser()
	kim.team("rotfuchs", false)
	const at = "/api/v1/teams/rotfuchs"
	code := kim.invite("rotfuchs", apigen.TeamInviteRequest{
		Role: apigen.JoinRoleEditor, Note: ptr("For the boss"), ExpiresInDays: ptr(7), MaxUses: ptr(1),
	})

	list := get[apigen.TeamInviteList](kim, at+"/invites").Invites
	if len(list) != 1 || list[0].Note != "For the boss" || list[0].CreatedBy != "kim" || list[0].Uses != 0 || list[0].MaxUses == nil {
		t.Errorf("the invites %+v", list)
	}
	rec := visitor.check(code)
	expect(t, rec, http.StatusOK, "")
	check := decode[apigen.TeamInviteCheck](t, rec)
	if check.Team.Name != "Team rotfuchs" || check.Team.Slug != "rotfuchs" || check.Role != apigen.JoinRoleEditor || check.ExpiresAt == nil {
		t.Errorf("a visitor with the link sees %+v", check)
	}
	expect(t, visitor.join(code), http.StatusUnauthorized, "")

	rec = boss.join(code)
	expect(t, rec, http.StatusOK, "")
	if team := decode[apigen.Team](t, rec); team.Role == nil || *team.Role != apigen.TeamRoleEditor || team.Members != 2 || team.OpenRequests != nil {
		t.Errorf("joined %s", rec.Body)
	}
	expect(t, visitor.check(code), http.StatusGone, "")
	expect(t, boss.join(code), http.StatusOK, "") // in it already
	expect(t, boss.join("unknown"), http.StatusGone, "")

	// A team invite makes no account.
	expect(t, visitor.do(http.MethodPost, "/api/v1/accounts",
		apigen.PasswordSignUpRequest{Invite: code, Username: "sneaky", DisplayName: "S", Password: "correct horse battery"}), http.StatusGone, "")

	open := kim.invite("rotfuchs", apigen.TeamInviteRequest{Role: apigen.JoinRoleViewer})
	if check := decode[apigen.TeamInviteCheck](t, visitor.check(open)); check.ExpiresAt != nil || check.Team.Name == "" {
		t.Errorf("an invite without an end %+v", check)
	}
	expect(t, kim.do(http.MethodDelete, at+"/members/"+boss.id().String(), nil), http.StatusNoContent, "")
	expect(t, boss.join(open), http.StatusForbidden, app.CodeRemoved)

	id := get[apigen.TeamInviteList](kim, at+"/invites").Invites[0].Id
	expect(t, kim.do(http.MethodDelete, fmt.Sprintf("%s/invites/%s", at, id), nil), http.StatusNoContent, "")
	expect(t, kim.do(http.MethodDelete, fmt.Sprintf("%s/invites/%s", at, id), nil), http.StatusNotFound, "")
	expect(t, kim.do(http.MethodPost, at+"/invites", map[string]string{"role": "admin"}), http.StatusBadRequest, "")
	for range 20 {
		kim.invite("rotfuchs", apigen.TeamInviteRequest{Role: apigen.JoinRoleViewer})
	}
	expect(t, kim.do(http.MethodPost, at+"/invites", apigen.TeamInviteRequest{Role: apigen.JoinRoleViewer}), http.StatusConflict, app.CodeTooManyInvites)
}

func TestMembersAndOwner(t *testing.T) {
	s := newSite(t)
	boss, kim := s.people()
	visitor := s.browser()
	kim.team("rotfuchs", true)
	const at = "/api/v1/teams/rotfuchs"

	// Outside, a member is a display name and nothing else.
	type anything struct{ Members []map[string]any }
	for name, b := range map[string]*browser{"boss": boss, "a visitor": visitor} {
		members := get[anything](b, at+"/members").Members
		if len(members) != 1 || !maps.Equal(members[0], map[string]any{"displayName": "Kim"}) {
			t.Errorf("%s sees %v", name, members)
		}
	}

	expect(t, boss.do(http.MethodPost, at+"/join-requests", nil), http.StatusNoContent, "")
	if team := get[apigen.Team](boss, at); !team.Requested || team.OpenRequests != nil || team.Role != nil {
		t.Errorf("having asked, boss sees %+v", team)
	}
	if team := get[apigen.Team](kim, at); team.OpenRequests == nil || *team.OpenRequests != 1 || team.Requested {
		t.Errorf("kim sees %+v", team)
	}
	requests := get[apigen.JoinRequestList](kim, at+"/join-requests").Requests
	if len(requests) != 1 || requests[0].Username != "boss" || requests[0].Account != boss.id() {
		t.Fatalf("requests %+v", requests)
	}
	request := at + "/join-requests/" + boss.id().String()
	expect(t, kim.do(http.MethodPost, request, map[string]string{"role": "admin"}), http.StatusBadRequest, "")
	expect(t, kim.do(http.MethodPost, request, apigen.JoinRequestAnswer{Role: apigen.JoinRoleViewer}), http.StatusNoContent, "")
	expect(t, kim.do(http.MethodDelete, request, nil), http.StatusNotFound, "")

	member := at + "/members/" + boss.id().String()
	expect(t, kim.do(http.MethodPatch, member, map[string]string{"role": "owner"}), http.StatusBadRequest, "")
	expect(t, kim.do(http.MethodPatch, member, map[string]string{"role": "admin"}), http.StatusNoContent, "")
	members := get[apigen.TeamMemberList](boss, at+"/members").Members
	if len(members) != 2 || *members[0].Role != apigen.TeamRoleOwner || *members[1].Role != apigen.TeamRoleAdmin ||
		*members[1].Username != "boss" || *members[1].Id != boss.id() || members[1].JoinedAt.IsZero() {
		t.Errorf("members %+v", members)
	}

	expect(t, kim.do(http.MethodDelete, at+"/members/"+kim.id().String(), nil), http.StatusConflict, app.CodeOwnerStays)
	s.ahead = actor.RecentSignIn + time.Minute
	expect(t, kim.do(http.MethodPut, at+"/owner", apigen.TeamHandOver{Account: boss.id()}), http.StatusForbidden, actor.CodeSignInAgain)
	s.ahead = 0
	expect(t, kim.do(http.MethodPut, at+"/owner", apigen.TeamHandOver{Account: boss.id()}), http.StatusNoContent, "")
	expect(t, kim.do(http.MethodDelete, at+"/members/"+kim.id().String(), nil), http.StatusNoContent, "")

	expect(t, boss.do(http.MethodPatch, at, apigen.TeamChange{AcceptsRequests: ptr(false)}), http.StatusOK, "")
	expect(t, kim.do(http.MethodPost, at+"/join-requests", nil), http.StatusConflict, "")
}

// On every path below a team, a private one answers someone outside it like one that doesn't exist.
func TestAPrivateTeamHidesEverywhere(t *testing.T) {
	s := newSite(t)
	boss, kim := s.people()
	kim.team("rotfuchs", false)
	kims := kim.id().String()
	for _, op := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/members", nil},
		{http.MethodPatch, "/members/" + kims, map[string]string{"role": "viewer"}},
		{http.MethodDelete, "/members/" + kims, nil},
		{http.MethodDelete, "/members/" + boss.id().String(), nil},
		{http.MethodPut, "/owner", apigen.TeamHandOver{Account: boss.id()}},
		{http.MethodGet, "/details", nil},
		{http.MethodPatch, "/details", apigen.TeamDetailsChange{Voice: ptr("x")}},
		{http.MethodGet, "/roster", nil},
		{http.MethodPatch, "/roster/1", apigen.RosterPlaceChange{}},
		{http.MethodGet, "/invites", nil},
		{http.MethodPost, "/invites", apigen.TeamInviteRequest{Role: apigen.JoinRoleViewer}},
		{http.MethodDelete, "/invites/" + uuid.NewString(), nil},
		{http.MethodGet, "/join-requests", nil},
		{http.MethodPost, "/join-requests", nil},
		{http.MethodPost, "/join-requests/" + kims, apigen.JoinRequestAnswer{Role: apigen.JoinRoleViewer}},
		{http.MethodDelete, "/join-requests/" + kims, nil},
		{http.MethodDelete, "/join-requests/" + boss.id().String(), nil},
	} {
		answer := func(slug string) string {
			rec := boss.do(op.method, "/api/v1/teams/"+slug+op.path, op.body)
			expect(t, rec, http.StatusNotFound, "")
			p := decode[httpx.Problem](t, rec)
			p.RequestID = ""
			return fmt.Sprintf("%+v %v", p, slices.Sorted(maps.Keys(rec.Header())))
		}
		if private, unknown := answer("rotfuchs"), answer("nobody-has-this"); private != unknown {
			t.Errorf("%s %s: a private team answers %s, an unknown one %s", op.method, op.path, private, unknown)
		}
	}
}
