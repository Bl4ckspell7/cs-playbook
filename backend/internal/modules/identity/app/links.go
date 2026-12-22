package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// RecentSignIn is how long after signing in a session may change the account's sign-in methods. A
// stolen session cookie then can't add a way in of its own, or take the owner's away.
const RecentSignIn = 10 * time.Minute

// The codes of the failures the settings word themselves.
const (
	CodeSignInAgain = "sign-in-again"
	CodeHasProvider = "has-provider"
	CodeLastMethod  = "last-method"
)

// A link flow comes back to the settings. Its state starts with linkState, which no sign-in's does.
const (
	linkReturn = "/settings"
	linkState  = "link."
)

// recent fails unless the actor signed in within RecentSignIn.
func (s *Service) recent(a actor.Actor) error {
	if !a.SignedIn() {
		return apperr.New(apperr.Unauthenticated, msgNotSignedIn)
	}
	if s.now().Sub(a.SignedInAt) > RecentSignIn {
		return apperr.Coded(apperr.Forbidden, CodeSignInAgain, "Sign in again to change your sign-in methods.")
	}
	return nil
}

// SignInMethods are an account's ways to sign in.
type SignInMethods struct {
	Password bool
	Logins   []Login
	// RecentFor is how much longer the session may change them; 0 when it must sign in again first.
	RecentFor time.Duration
}

// SignInMethods returns the actor's sign-in methods.
func (s *Service) SignInMethods(ctx context.Context, a actor.Actor) (SignInMethods, error) {
	if !a.SignedIn() {
		return SignInMethods{}, apperr.New(apperr.Unauthenticated, msgNotSignedIn)
	}
	logins, err := s.store.LoginsOf(ctx, a.AccountID)
	if err != nil {
		return SignInMethods{}, err
	}
	password, err := s.store.HasPassword(ctx, a.AccountID)
	if err != nil {
		return SignInMethods{}, err
	}
	left := max(0, a.SignedInAt.Add(RecentSignIn).Sub(s.now()))
	return SignInMethods{Password: password, Logins: logins, RecentFor: left}, nil
}

// StartLink starts adding a login of provider to the actor's account. The provider's answer comes
// back through CompleteSignIn, which links instead of signing in.
func (s *Service) StartLink(ctx context.Context, a actor.Actor, provider, hint string) (Started, error) {
	if err := s.recent(a); err != nil {
		return Started{}, err
	}
	p, ok := s.providers[provider]
	if !ok {
		return Started{}, apperr.New(apperr.NotFound, msgNoSuchMethod)
	}
	logins, err := s.store.LoginsOf(ctx, a.AccountID)
	if err != nil {
		return Started{}, err
	}
	if slices.ContainsFunc(logins, func(l Login) bool { return l.Provider == provider }) {
		return Started{}, apperr.Coded(apperr.Conflict, CodeHasProvider, "Your account has a sign-in of this kind already.")
	}
	now := s.now()
	account := a.AccountID
	f := Flow{
		Provider: provider, ReturnTo: linkReturn, LinkAccount: &account,
		Verifier: token.New(token.Long), ExpiresAt: now.Add(flowLifetime),
	}
	state := linkState + token.New(token.Long)
	target, err := p.Start(ctx, StartInput{
		State: state, Verifier: f.Verifier, Callback: s.callback(p.Name()), Hint: hint,
	})
	if err != nil {
		return Started{}, err
	}
	if err := s.store.CreateFlow(ctx, token.Hash(state), f, now); err != nil {
		return Started{}, err
	}
	return Started{URL: target, State: state, ExpiresAt: f.ExpiresAt}, nil
}

var (
	errLinkTaken   = errors.New("identity: the login belongs to another account")
	errHasProvider = errors.New("identity: the account has a login of this provider")
)

// completeLink adds the login the provider vouched for to the flow's account. The browser must still
// be signed in to that account: a session that changed hands meanwhile gets nothing linked.
func (s *Service) completeLink(ctx context.Context, f Flow, state string, who External, now time.Time, session string) (Completed, error) {
	done := Completed{Link: true, ReturnTo: f.ReturnTo}
	account := *f.LinkAccount
	err := s.store.InTx(ctx, func(st Store) error {
		// The same answer may arrive twice at once: only the first one counts.
		if _, err := st.FlowByState(ctx, token.Hash(state), now, true); errors.Is(err, ErrNotFound) {
			done.Outcome = Expired
			return nil
		} else if err != nil {
			return err
		}
		if err := st.DeleteFlow(ctx, f.ID); err != nil {
			return err
		}
		sess, err := st.SessionByToken(ctx, token.Hash(session), now)
		if errors.Is(err, ErrNotFound) || err == nil && sess.AccountID != account {
			done.Outcome = Expired
			return nil
		}
		if err != nil {
			return err
		}
		if err := st.LockAccount(ctx, account); err != nil {
			return err
		}
		switch owner, err := st.AccountByLogin(ctx, f.Provider, who.Subject); {
		case err == nil && owner.ID == account:
			done.Outcome = Linked
			return nil
		case err == nil:
			done.Outcome = LinkTaken
			return nil
		case !errors.Is(err, ErrNotFound):
			return err
		}
		logins, err := st.LoginsOf(ctx, account)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(logins, func(l Login) bool { return l.Provider == f.Provider }) {
			done.Outcome = HasProvider
			return nil
		}
		switch err := st.CreateLogin(ctx, f.Provider, who, account); {
		case errors.Is(err, ErrLoginTaken): // another account took it this very moment
			return errLinkTaken
		case errors.Is(err, ErrProviderTaken):
			return errHasProvider
		case err != nil:
			return err
		}
		done.Outcome = Linked
		return nil
	})
	switch {
	case errors.Is(err, errLinkTaken):
		done.Outcome, err = LinkTaken, s.store.DeleteFlow(ctx, f.ID)
	case errors.Is(err, errHasProvider):
		done.Outcome, err = HasProvider, s.store.DeleteFlow(ctx, f.ID)
	}
	if err != nil {
		return Completed{Link: true, ReturnTo: f.ReturnTo}, err
	}
	if done.Outcome == Linked {
		s.logger.InfoContext(ctx, "sign-in method linked", "provider", f.Provider, "account", account)
	}
	return done, nil
}

// Unlink removes the actor's login of provider, and signs the account out everywhere but in this
// session, so whoever signed in with that login is out too. The account keeps at least one way to
// sign in that works: its password, or a login whose provider this instance offers.
func (s *Service) Unlink(ctx context.Context, a actor.Actor, provider, session string) error {
	if err := s.recent(a); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(st Store) error {
		// Two removals at once would each see the other's method left.
		if err := st.LockAccount(ctx, a.AccountID); err != nil {
			return err
		}
		logins, err := st.LoginsOf(ctx, a.AccountID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(logins, func(l Login) bool { return l.Provider == provider }) {
			return apperr.New(apperr.NotFound, "This sign-in method isn't linked to your account.")
		}
		password, err := st.HasPassword(ctx, a.AccountID)
		if err != nil {
			return err
		}
		other := slices.ContainsFunc(logins, func(l Login) bool {
			_, offered := s.providers[l.Provider]
			return offered && l.Provider != provider
		})
		if !other && (!password || s.hasher == nil) {
			return apperr.Coded(apperr.Conflict, CodeLastMethod, "This is your only way to sign in, so it stays.")
		}
		if _, err := st.DeleteLogin(ctx, a.AccountID, provider); err != nil {
			return err
		}
		if err := st.DeleteOtherSessions(ctx, a.AccountID, token.Hash(session)); err != nil {
			return err
		}
		s.logger.InfoContext(ctx, "sign-in method removed", "provider", provider, "account", a.AccountID)
		return nil
	})
}

// findName asks a provider that answers without names for one, to suggest on the sign-up form. Only
// for someone new: a known login signs in and needs none. A failure costs only the suggestion.
func (s *Service) findName(ctx context.Context, p LoginProvider, subject string) string {
	nf, ok := p.(NameFinder)
	if !ok {
		return ""
	}
	if _, err := s.store.AccountByLogin(ctx, p.Name(), subject); !errors.Is(err, ErrNotFound) {
		return ""
	}
	name, err := nf.FindName(ctx, subject)
	if err != nil {
		s.logger.WarnContext(ctx, "looking up the name failed", "provider", p.Name(), "err", err)
		return ""
	}
	return name
}
