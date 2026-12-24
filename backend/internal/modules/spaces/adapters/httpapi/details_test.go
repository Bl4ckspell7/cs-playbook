package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
)

func TestDetailsAndRoster(t *testing.T) {
	s := newSite(t)
	boss, kim := s.people()
	visitor := s.browser()
	kim.team("rotfuchs", true)
	const details, roster = "/api/v1/teams/rotfuchs/details", "/api/v1/teams/rotfuchs/roster"

	if d := get[apigen.TeamDetails](kim, details); d != (apigen.TeamDetails{}) {
		t.Errorf("a new team's details %+v", d)
	}
	full := apigen.TeamDetails{Server: "203.0.113.10:27015", ServerPassword: "sample-pass", Voice: "Mumble"}
	rec := kim.do(http.MethodPatch, details, full)
	expect(t, rec, http.StatusOK, "")
	if d := get[apigen.TeamDetails](kim, details); d != full || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("stored %+v, %v", d, rec.Header())
	}
	expect(t, kim.do(http.MethodPatch, details, apigen.TeamDetailsChange{Server: ptr("a.example; quit")}), http.StatusBadRequest, "")

	rec = kim.do(http.MethodPatch, roster+"/2", apigen.RosterPlaceChange{
		Player: &apigen.RosterPlayer{Account: ptr(kim.id())}, Colour: ptr(apigen.RosterColourBlue), Roles: &[]string{"igl"},
	})
	expect(t, rec, http.StatusOK, "")
	places := decode[apigen.Roster](t, rec).Places
	if len(places) != 5 || places[0].Colour != apigen.RosterColourGreen || places[0].Account != nil || places[0].Name != nil || places[0].Roles == nil ||
		*places[1].Account != kim.id() || *places[1].Username != "kim" || *places[1].Name != "Kim" || places[1].Roles[0] != "IGL" {
		t.Errorf("the roster %s", rec.Body)
	}
	rec = kim.do(http.MethodPatch, roster+"/1", apigen.RosterPlaceChange{Player: &apigen.RosterPlayer{Name: ptr("Stand-in")}})
	expect(t, rec, http.StatusOK, "")
	if p := get[apigen.Roster](kim, roster).Places[0]; p.Account != nil || p.Username != nil || *p.Name != "Stand-in" {
		t.Errorf("place 1 %+v", p)
	}
	expect(t, kim.do(http.MethodPatch, roster+"/6", apigen.RosterPlaceChange{}), http.StatusBadRequest, "")
	expect(t, kim.do(http.MethodPatch, roster+"/1", map[string]string{"colour": "red"}), http.StatusBadRequest, "")
	expect(t, kim.do(http.MethodPatch, roster+"/1", apigen.RosterPlaceChange{Player: &apigen.RosterPlayer{Account: ptr(uuid.New())}}), http.StatusConflict, "")

	// The page is public, these aren't.
	for _, target := range []string{details, roster} {
		expect(t, visitor.do(http.MethodGet, target, nil), http.StatusUnauthorized, "")
		expect(t, boss.do(http.MethodGet, target, nil), http.StatusForbidden, "")
	}
	expect(t, boss.do(http.MethodPatch, details, full), http.StatusForbidden, "")
	expect(t, boss.do(http.MethodPatch, roster+"/1", apigen.RosterPlaceChange{}), http.StatusForbidden, "")

	other, err := seal.New("Hx4dHBsaGRgXFhUUExIREA8ODQwLCgkIBwYFBAMCAQA=")
	if err != nil {
		t.Fatal(err)
	}
	*s.box = *other // another key, as after losing the first one
	expect(t, kim.do(http.MethodGet, details, nil), http.StatusConflict, app.CodeDetailsUnreadable)
	expect(t, kim.do(http.MethodPatch, details, apigen.TeamDetailsChange{Voice: ptr("x")}), http.StatusConflict, app.CodeDetailsUnreadable)
	expect(t, kim.do(http.MethodPatch, details, full), http.StatusOK, "")
}
