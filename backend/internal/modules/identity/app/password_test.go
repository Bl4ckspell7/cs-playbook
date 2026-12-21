package app_test

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

// fakeHasher stores "$fake$<password>"; a stored "$old$<password>" stands for a hash made with
// outdated parameters. It counts what it is asked to do; onVerify, if set, runs during a verify.
type fakeHasher struct {
	hashes, verifies atomic.Int64
	onVerify         func()
}

func (f *fakeHasher) Hash(_ context.Context, password string) (string, error) {
	f.hashes.Add(1)
	return "$fake$" + password, nil
}

func (f *fakeHasher) Verify(_ context.Context, password, encoded string) (ok, outdated bool, err error) {
	f.verifies.Add(1)
	if f.onVerify != nil {
		f.onVerify()
	}
	if old, isOld := strings.CutPrefix(encoded, "$old$"); isOld {
		return old == password, old == password, nil
	}
	stored, isFake := strings.CutPrefix(encoded, "$fake$")
	if !isFake {
		return false, false, errors.New("not a fake hash")
	}
	return stored == password, false, nil
}

type commonList map[string]bool

func (c commonList) Contains(password string) bool { return c[strings.ToLower(password)] }

const (
	goodPassword = "correct horse battery"
	homeIP       = "198.51.100.7"
)

func ip(s string) netip.Addr { return netip.MustParseAddr(s) }

// passwordSignUp signs up username with a password through invite.
func (h *harness) passwordSignUp(invite, username, password string) app.PasswordSet {
	h.t.Helper()
	set, err := h.svc.SignUpWithPassword(h.t.Context(), app.PasswordSignUp{
		Invite: invite, Username: username, DisplayName: "Display " + username, Password: password,
	})
	if err != nil {
		h.t.Fatalf("SignUpWithPassword %s: %v", username, err)
	}
	return set
}

func (h *harness) signIn(username, password, from string) (app.PasswordSignedIn, error) {
	return h.svc.SignInWithPassword(h.t.Context(), app.PasswordSignIn{Username: username, Password: password, ClientIP: ip(from)})
}

// signedIn reports whether a session token still works.
func (h *harness) signedIn(sessionToken string) bool {
	h.t.Helper()
	_, ok, err := h.svc.Authenticate(h.t.Context(), sessionToken)
	if err != nil {
		h.t.Fatal(err)
	}
	return ok
}

func wantFailure(t *testing.T, err error, kind apperr.Kind, detail string) {
	t.Helper()
	ae := apperr.As(err)
	if ae == nil || ae.Kind != kind || detail != "" && ae.Detail != detail {
		t.Fatalf("error %v, want kind %d %q", err, kind, detail)
	}
}

func wantWait(t *testing.T, err error, retryAfter time.Duration) {
	t.Helper()
	ae := apperr.As(err)
	if ae == nil || ae.Kind != apperr.TooMany || ae.RetryAfter != retryAfter {
		t.Fatalf("error %#v, want TooMany for %v", err, retryAfter)
	}
}

func TestPasswordSignUpAndSignIn(t *testing.T) {
	h := newHarness(t)
	code := h.invite(h.admin(), 1)
	set := h.passwordSignUp(code, "Alice", goodPassword)
	if set.Account.Username != "Alice" || set.Account.Admin || !h.signedIn(set.Session.Token) {
		t.Fatalf("signed up %+v", set.Account)
	}
	if len(set.RecoveryCodes) != 10 || len(slices.Compact(slices.Sorted(slices.Values(set.RecoveryCodes)))) != 10 {
		t.Fatalf("recovery codes %v: want 10 different ones", set.RecoveryCodes)
	}
	_, err := h.svc.SignUpWithPassword(t.Context(), app.PasswordSignUp{
		Invite: code, Username: "bob", DisplayName: "Bob", Password: goodPassword,
	})
	wantFailure(t, err, apperr.Gone, "")

	in, err := h.svc.SignInWithPassword(t.Context(), app.PasswordSignIn{
		Username: "ALICE", Password: goodPassword, ClientIP: ip(homeIP), OldSession: set.Session.Token,
	})
	if err != nil || in.Account.ID != set.Account.ID || !h.signedIn(in.Session.Token) {
		t.Fatalf("SignInWithPassword: %+v, %v", in, err)
	}
	if h.signedIn(set.Session.Token) {
		t.Error("the browser's old session still works")
	}
	if got := h.svc.Methods(); !slices.Equal(got, []string{"other", "password", "test"}) {
		t.Errorf("methods %v", got)
	}
}

func TestEveryWrongSignInIsAnsweredAlike(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	h.passwordSignUp(h.invite(admin, 1), "alice", goodPassword)
	h.signUp(h.invite(admin, 1), "bob-subject", "bob") // no password
	for _, tc := range []struct{ username, password string }{
		{"alice", "not the password"},
		{"nobody", goodPassword},
		{"bob", goodPassword},
	} {
		before := h.hasher.verifies.Load()
		_, err := h.signIn(tc.username, tc.password, homeIP)
		wantFailure(t, err, apperr.Unauthenticated, "Wrong username or password.")
		if n := h.hasher.verifies.Load() - before; n != 1 {
			t.Errorf("%s: %d verifies, want 1 so every answer takes as long", tc.username, n)
		}
	}
}

func TestFailedSignInsSlowDown(t *testing.T) {
	h := newHarness(t)
	h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	for range 5 {
		_, err := h.signIn("alice", "wrong", homeIP)
		wantFailure(t, err, apperr.Unauthenticated, "")
	}
	_, err := h.signIn("Alice", "wrong", homeIP)
	wantWait(t, err, time.Second)

	before := h.hasher.verifies.Load()
	_, err = h.signIn("alice", goodPassword, "203.0.113.50") // the right password, from elsewhere
	wantWait(t, err, time.Second)
	if h.hasher.verifies.Load() != before {
		t.Error("a blocked attempt ran the hash")
	}

	// Each further failure doubles the block, up to 15 minutes.
	want := time.Second
	for range 12 {
		h.advance(want)
		want = min(2*want, 15*time.Minute)
		_, err = h.signIn("alice", "wrong", homeIP)
		wantWait(t, err, want)
	}
	if want != 15*time.Minute {
		t.Fatalf("the block grew to %v only", want)
	}

	// Once the block ends the right password works, and the count starts again.
	h.advance(want)
	if _, err := h.signIn("alice", goodPassword, homeIP); err != nil {
		t.Fatalf("right password after the block: %v", err)
	}
	_, err = h.signIn("alice", "wrong", homeIP)
	wantFailure(t, err, apperr.Unauthenticated, "")
}

func TestParallelAttemptsTakeTurns(t *testing.T) {
	h := newHarness(t)
	h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	before := h.hasher.verifies.Load()
	var wg sync.WaitGroup
	var tooMany atomic.Int64
	for range 20 {
		wg.Go(func() {
			if _, err := h.signIn("alice", "wrong", homeIP); kind(err) == apperr.TooMany {
				tooMany.Add(1)
			}
		})
	}
	wg.Wait()
	// 5 free attempts and the one that starts the block get their password checked; the others wait.
	if n := h.hasher.verifies.Load() - before; n != 6 {
		t.Errorf("%d passwords checked, want 6", n)
	}
	if n := tooMany.Load(); n != 15 {
		t.Errorf("%d told to wait, want 15", n)
	}
}

func TestAPasswordChangedDuringTheCheckWins(t *testing.T) {
	h := newHarness(t)
	set := h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	// A recovery commits while this sign-in's password is being checked against the old hash.
	h.hasher.onVerify = func() {
		if _, err := h.pool.Exec(context.Background(), `UPDATE identity.password SET hash = $1 WHERE account_id = $2`,
			"$fake$a whole new password", set.Account.ID); err != nil {
			t.Error(err)
		}
	}
	_, err := h.signIn("alice", goodPassword, homeIP)
	wantFailure(t, err, apperr.Unauthenticated, "Wrong username or password.")
	h.hasher.onVerify = nil
	if _, err := h.signIn("alice", "a whole new password", homeIP); err != nil {
		t.Fatalf("the new password: %v", err)
	}
}

func TestFailuresAreForgottenAfterAnHour(t *testing.T) {
	h := newHarness(t)
	for range 5 {
		_, err := h.signIn("nobody", "wrong", homeIP)
		wantFailure(t, err, apperr.Unauthenticated, "")
	}
	h.advance(time.Hour)
	for range 5 {
		_, err := h.signIn("nobody", "wrong", homeIP)
		wantFailure(t, err, apperr.Unauthenticated, "")
	}
	_, err := h.signIn("nobody", "wrong", homeIP)
	wantWait(t, err, time.Second)
}

func TestFailuresFromOneAddressSlowDown(t *testing.T) {
	for _, tc := range []struct{ name, from, sameNet, otherNet string }{
		{"IPv4", "203.0.113.9", "203.0.113.9", "203.0.113.10"},
		{"IPv6 by its /64", "2001:db8:1:2::1", "2001:db8:1:2:ffff::9", "2001:db8:1:3::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			for i := range 100 {
				_, err := h.signIn(fmt.Sprintf("user%d", i), "wrong", tc.from)
				wantFailure(t, err, apperr.Unauthenticated, "")
			}
			_, err := h.signIn("user100", "wrong", tc.sameNet)
			wantWait(t, err, time.Second)
			_, err = h.signIn("user101", "wrong", tc.otherNet)
			wantFailure(t, err, apperr.Unauthenticated, "")
		})
	}
}

func TestPasswordRules(t *testing.T) {
	h := newHarness(t)
	code := h.invite(h.admin(), 1)
	for _, tc := range []struct{ username, password, code string }{
		{"alice", "too short", "password-short"},
		{"alice", "alice in wonderland", "password-has-name"},
		{"alice", "QWERTY123456", "password-common"},
	} {
		_, err := h.svc.SignUpWithPassword(t.Context(), app.PasswordSignUp{
			Invite: code, Username: tc.username, DisplayName: "Alice", Password: tc.password,
		})
		if ae := apperr.As(err); ae == nil || ae.Kind != apperr.Invalid || ae.Code != tc.code {
			t.Errorf("password %q: %#v, want Invalid %s", tc.password, err, tc.code)
		}
	}
	_, err := h.svc.SignUpWithPassword(t.Context(), app.PasswordSignUp{
		Invite: code, Username: "a b", DisplayName: "Alice", Password: goodPassword,
	})
	wantFailure(t, err, apperr.Invalid, "")

	// Full-width letters are the same password as plain ones (NFKC), and the invite still works.
	h.passwordSignUp(code, "alice", "ｃｏｒｒｅｃｔ ｈｏｒｓｅ ｂａｔｔｅｒｙ")
	if _, err := h.signIn("alice", goodPassword, homeIP); err != nil {
		t.Fatalf("sign in with the plain letters: %v", err)
	}
}

func TestOneUseInviteTakesOnePasswordSignUp(t *testing.T) {
	h := newHarness(t)
	code := h.invite(h.admin(), 1)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range 2 {
		wg.Go(func() {
			_, errs[i] = h.svc.SignUpWithPassword(t.Context(), app.PasswordSignUp{
				Invite: code, Username: fmt.Sprintf("racer%d", i), DisplayName: "Racer", Password: goodPassword,
			})
		})
	}
	wg.Wait()
	ok, gone := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case kind(err) == apperr.Gone:
			gone++
		default:
			t.Fatal(err)
		}
	}
	if ok != 1 || gone != 1 {
		t.Fatalf("%d sign-ups, %d gone; want 1 and 1", ok, gone)
	}
}

func TestTheBootstrapLinkWithAPassword(t *testing.T) {
	h := newHarness(t)
	link, _, err := h.svc.Bootstrap(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	set := h.passwordSignUp(codeOf(t, link), "boss", goodPassword)
	if !set.Account.Admin {
		t.Fatal("the bootstrap link made no admin")
	}
}

func TestRecovery(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	set := h.passwordSignUp(h.invite(admin, 1), "alice", goodPassword)
	ctx := t.Context()
	// Typed sloppily: upper case, spaces for dashes.
	typed := strings.ToUpper(strings.ReplaceAll(set.RecoveryCodes[3], "-", " "))
	rec, err := h.svc.Recover(ctx, app.Recovery{
		Username: "alice", Code: typed, Password: "a whole new password", ClientIP: ip(homeIP),
	})
	if err != nil || rec.CodesLeft != 9 || rec.Account.ID != set.Account.ID || !h.signedIn(rec.Session.Token) {
		t.Fatalf("Recover: %+v, %v", rec, err)
	}
	if h.signedIn(set.Session.Token) {
		t.Error("the session from before the recovery still works")
	}
	if _, err := h.signIn("alice", "a whole new password", homeIP); err != nil {
		t.Errorf("new password: %v", err)
	}
	_, err = h.signIn("alice", goodPassword, homeIP)
	wantFailure(t, err, apperr.Unauthenticated, "")

	h.signUp(h.invite(admin, 1), "bob-subject", "bob") // no password, no codes
	for _, tc := range []struct{ username, code string }{
		{"alice", set.RecoveryCodes[3]}, // used up
		{"alice", "not a code"},
		{"nobody", set.RecoveryCodes[4]},
		{"bob", set.RecoveryCodes[4]},
	} {
		_, err := h.svc.Recover(ctx, app.Recovery{Username: tc.username, Code: tc.code, Password: "another new password"})
		wantFailure(t, err, apperr.Unauthenticated, "Wrong username or recovery code.")
	}
	// A new password that breaks a rule isn't a failed attempt.
	_, err = h.svc.Recover(ctx, app.Recovery{Username: "alice", Code: set.RecoveryCodes[4], Password: "short"})
	wantFailure(t, err, apperr.Invalid, "")
}

func TestSignInsAndRecoveriesAtOnce(t *testing.T) {
	h := newHarness(t)
	set := h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	_, _ = h.signIn("alice", "a typo", homeIP) // the username has a throttle row
	// A slower hash keeps the transactions overlapping.
	h.hasher.onVerify = func() { time.Sleep(2 * time.Millisecond) }
	var wg sync.WaitGroup
	internal := make(chan error, 20)
	report := func(err error) {
		if err != nil && apperr.As(err) == nil {
			internal <- err
		}
	}
	for i := range 10 {
		wg.Go(func() {
			_, err := h.signIn("alice", goodPassword, homeIP)
			report(err)
		})
		wg.Go(func() {
			_, err := h.svc.Recover(t.Context(), app.Recovery{
				Username: "alice", Code: set.RecoveryCodes[i], Password: goodPassword, ClientIP: ip(homeIP),
			})
			report(err)
		})
	}
	wg.Wait()
	close(internal)
	for err := range internal {
		t.Errorf("internal error, such as a deadlock: %v", err)
	}
}

func TestRecoveryCountsAgainstSignIn(t *testing.T) {
	h := newHarness(t)
	h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	for range 5 {
		_, err := h.svc.Recover(t.Context(), app.Recovery{Username: "alice", Code: "wrong", Password: "a whole new password"})
		wantFailure(t, err, apperr.Unauthenticated, "")
	}
	_, err := h.signIn("alice", "wrong", homeIP)
	wantWait(t, err, time.Second)
}

func TestPasswordReset(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	ctx := t.Context()
	set := h.passwordSignUp(h.invite(admin, 1), "alice", goodPassword)
	other, err := h.signIn("alice", goodPassword, homeIP)
	if err != nil {
		t.Fatal(err)
	}

	link, expires, err := h.svc.CreatePasswordReset(ctx, "ALICE", nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, ok := strings.CutPrefix(link, publicURL+"/reset#")
	if !ok || tok == "" || !expires.Equal(h.now.Add(24*time.Hour)) {
		t.Fatalf("link %q, expires %v", link, expires)
	}
	r, err := h.svc.CheckPasswordReset(ctx, tok)
	if err != nil || r.Username != "alice" {
		t.Fatalf("CheckPasswordReset: %+v, %v", r, err)
	}
	_, err = h.svc.ResetPassword(ctx, app.NewPassword{Token: tok, Password: "alice's new password"})
	wantFailure(t, err, apperr.Invalid, "")

	reset, err := h.svc.ResetPassword(ctx, app.NewPassword{Token: tok, Password: "a brand new password"})
	if err != nil || reset.Account.ID != set.Account.ID || len(reset.RecoveryCodes) != 10 || !h.signedIn(reset.Session.Token) {
		t.Fatalf("ResetPassword: %+v, %v", reset, err)
	}
	if h.signedIn(set.Session.Token) || h.signedIn(other.Session.Token) {
		t.Error("a session from before the reset still works")
	}
	if _, err := h.signIn("alice", "a brand new password", homeIP); err != nil {
		t.Errorf("new password: %v", err)
	}
	_, err = h.svc.Recover(ctx, app.Recovery{Username: "alice", Code: set.RecoveryCodes[0], Password: "yet another password"})
	wantFailure(t, err, apperr.Unauthenticated, "")
	if _, err := h.svc.Recover(ctx, app.Recovery{Username: "alice", Code: reset.RecoveryCodes[0], Password: "yet another password"}); err != nil {
		t.Errorf("a new recovery code: %v", err)
	}

	_, err = h.svc.ResetPassword(ctx, app.NewPassword{Token: tok, Password: "a brand new password"})
	wantFailure(t, err, apperr.Gone, "")
	_, err = h.svc.CheckPasswordReset(ctx, tok)
	wantFailure(t, err, apperr.Gone, "")

	_, _, err = h.svc.CreatePasswordReset(ctx, "nobody", nil)
	wantFailure(t, err, apperr.NotFound, "")
}

func TestANewResetLinkEndsTheOlder(t *testing.T) {
	h := newHarness(t)
	h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	ctx := t.Context()
	first, _, _ := h.svc.CreatePasswordReset(ctx, "alice", nil)
	second, _, _ := h.svc.CreatePasswordReset(ctx, "alice", nil)
	_, err := h.svc.CheckPasswordReset(ctx, strings.TrimPrefix(first, publicURL+"/reset#"))
	wantFailure(t, err, apperr.Gone, "")
	if _, err := h.svc.CheckPasswordReset(ctx, strings.TrimPrefix(second, publicURL+"/reset#")); err != nil {
		t.Fatalf("the newer link: %v", err)
	}
	h.advance(24 * time.Hour)
	_, err = h.svc.CheckPasswordReset(ctx, strings.TrimPrefix(second, publicURL+"/reset#"))
	wantFailure(t, err, apperr.Gone, "")
}

func TestAResetGivesAnAccountWithoutPasswordOne(t *testing.T) {
	h := newHarness(t)
	h.signUp(h.invite(h.admin(), 1), "bob-subject", "bob")
	link, _, err := h.svc.CreatePasswordReset(t.Context(), "bob", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.svc.ResetPassword(t.Context(), app.NewPassword{
		Token: strings.TrimPrefix(link, publicURL+"/reset#"), Password: goodPassword,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.signIn("bob", goodPassword, homeIP); err != nil {
		t.Fatalf("sign in with the new password: %v", err)
	}
}

func TestAnOutdatedHashIsReplacedAtSignIn(t *testing.T) {
	h := newHarness(t)
	set := h.passwordSignUp(h.invite(h.admin(), 1), "alice", goodPassword)
	ctx := t.Context()
	if _, err := h.pool.Exec(ctx, `UPDATE identity.password SET hash = $1 WHERE account_id = $2`,
		"$old$"+goodPassword, set.Account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.signIn("alice", goodPassword, homeIP); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := h.pool.QueryRow(ctx, `SELECT hash FROM identity.password WHERE account_id = $1`, set.Account.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "$fake$"+goodPassword {
		t.Fatalf("hash %q was not replaced", hash)
	}
}

func TestWithoutAHasherThereAreNoPasswords(t *testing.T) {
	svc, err := app.New(app.Options{PublicURL: publicURL, Providers: []app.LoginProvider{fake{"test"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := svc.Methods(); !slices.Equal(got, []string{"test"}) {
		t.Errorf("methods %v", got)
	}
	_, err = svc.SignInWithPassword(t.Context(), app.PasswordSignIn{Username: "alice", Password: goodPassword})
	wantFailure(t, err, apperr.NotFound, "")
	if _, err := app.New(app.Options{PublicURL: publicURL, Providers: []app.LoginProvider{fake{"password"}}}); err == nil {
		t.Error("a provider took password sign-in's name")
	}
}
