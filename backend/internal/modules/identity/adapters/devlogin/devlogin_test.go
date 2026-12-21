package devlogin

import (
	"net/url"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

func TestRoundTrip(t *testing.T) {
	cb, _ := url.Parse("https://cs.example.org/auth/dev/callback")
	target, err := Provider{}.Start(t.Context(), app.StartInput{State: "s1", Callback: cb, Hint: "  Kim Jo "})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(target)
	if err != nil || u.IsAbs() || u.Path != "/auth/dev/callback" || u.Query().Get("state") != "s1" {
		t.Fatalf("start URL %q, %v: want the callback on this site with the state", target, err)
	}
	ext, err := Provider{}.Verify(t.Context(), app.VerifyInput{Query: u.Query()})
	if err != nil || ext != (app.External{Subject: "kim jo", Name: "Kim Jo"}) {
		t.Errorf("Verify: %+v, %v", ext, err)
	}
}

func TestEmptyNames(t *testing.T) {
	cb, _ := url.Parse("https://cs.example.org/auth/dev/callback")
	_, err := Provider{}.Start(t.Context(), app.StartInput{State: "s", Callback: cb, Hint: "  "})
	if ae := apperr.As(err); ae == nil || ae.Kind != apperr.Invalid {
		t.Errorf("Start without a name: %v, want Invalid", err)
	}
	if _, err := (Provider{}).Verify(t.Context(), app.VerifyInput{Query: url.Values{}}); err == nil {
		t.Error("Verify without a name: no error")
	}
}
