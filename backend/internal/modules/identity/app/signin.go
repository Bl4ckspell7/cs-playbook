package app

import (
	"cmp"
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// StartSignIn is a request to sign in with a provider.
type StartSignIn struct {
	Provider string
	ReturnTo string
	Invite   string // an invite code, for someone who may not have an account yet
	Hint     string
}

// Started is a sign-in under way: send the browser to URL and keep State in a cookie until it comes
// back.
type Started struct {
	URL       string
	State     string
	ExpiresAt time.Time
}

// StartSignIn records a flow and asks the provider where the browser goes.
func (s *Service) StartSignIn(ctx context.Context, in StartSignIn) (Started, error) {
	p, ok := s.providers[in.Provider]
	if !ok {
		return Started{}, apperr.New(apperr.NotFound, msgNoSuchMethod)
	}
	now := s.now()
	f := Flow{
		Provider: in.Provider, ReturnTo: domain.ReturnPath(in.ReturnTo),
		Verifier: token.New(token.Long), ExpiresAt: now.Add(flowLifetime),
	}
	if in.Invite != "" {
		inv, err := s.store.InviteByCode(ctx, token.Hash(in.Invite))
		if errors.Is(err, ErrNotFound) || err == nil && inv.Status(now) != domain.InviteActive {
			return Started{}, apperr.New(apperr.Gone, msgInviteGone)
		}
		if err != nil {
			return Started{}, err
		}
		f.InviteID = &inv.ID
	}

	state := token.New(token.Long)
	target, err := p.Start(ctx, StartInput{
		State: state, Verifier: f.Verifier, Callback: s.callback(p.Name()), Hint: in.Hint,
	})
	if err != nil {
		return Started{}, fmt.Errorf("identity: start %s sign-in: %w", p.Name(), err)
	}
	if err := s.store.CreateFlow(ctx, token.Hash(state), f, now); err != nil {
		return Started{}, err
	}
	return Started{URL: target, State: state, ExpiresAt: f.ExpiresAt}, nil
}

// Outcome is where a finished sign-in leads.
type Outcome int

// The outcomes of a provider's answer.
const (
	SignedIn    Outcome = iota + 1 // a known login: there is a session now
	NeedsSignUp                    // a new person with a valid invite: on to the sign-up form
	NoAccount                      // a new person without an invite
	InviteGone                     // a new person whose invite stopped working meanwhile
	Expired                        // no flow for this browser, or it ran out
	Failed                         // the provider's answer didn't check out
	Linked                         // a link flow: the login belongs to the account now
	LinkTaken                      // a link flow: the login belongs to another account
	HasProvider                    // a link flow: the account has another login of this provider
)

// NewSession is a session to put in a cookie.
type NewSession struct {
	Token     string
	ExpiresAt time.Time
}

// Completed says where the browser goes after the provider's answer.
type Completed struct {
	Outcome Outcome
	// Link is set for the answer to a link flow, which goes back to the settings, not to sign-in.
	Link     bool
	ReturnTo string
	Session  NewSession // for SignedIn
	// SignUpExpiresAt is how long the state cookie must now last, for NeedsSignUp.
	SignUpExpiresAt time.Time
}

// CompleteSignIn is the provider's answer as the callback received it.
type CompleteSignIn struct {
	Provider    string
	CookieState string // the state this browser was given at the start
	Query       url.Values
	OldSession  string // the browser's current session, which a new one replaces
}

// CompleteSignIn checks the answer against the flow this browser started and signs in, or prepares
// the sign-up. An error is an internal one; every expected failure is an Outcome.
func (s *Service) CompleteSignIn(ctx context.Context, in CompleteSignIn) (Completed, error) {
	state := in.Query.Get("state")
	// A link flow's state says so: its answer goes back to the settings even when the flow is gone.
	var base Completed
	if strings.HasPrefix(state, linkState) {
		base = Completed{Link: true, ReturnTo: linkReturn}
	}
	if in.CookieState == "" || subtle.ConstantTimeCompare([]byte(state), []byte(in.CookieState)) != 1 {
		base.Outcome = Expired
		return base, nil
	}
	now := s.now()
	f, err := s.store.FlowByState(ctx, token.Hash(state), now, false)
	switch {
	case errors.Is(err, ErrNotFound):
		base.Outcome = Expired
		return base, nil
	case err != nil:
		return base, err
	}
	link := f.LinkAccount != nil
	if f.Provider != in.Provider || f.Subject != "" { // another provider's flow, or an answer replayed
		return Completed{Outcome: Expired, Link: link, ReturnTo: f.ReturnTo}, nil
	}
	p, ok := s.providers[f.Provider]
	if !ok {
		return Completed{Outcome: Failed, Link: link, ReturnTo: f.ReturnTo}, s.store.DeleteFlow(ctx, f.ID)
	}

	ext, err := p.Verify(ctx, VerifyInput{
		State: state, Verifier: f.Verifier, Callback: s.callback(p.Name()), Query: in.Query,
	})
	if err == nil && ext.Subject == "" {
		err = errors.New("no subject")
	}
	if err != nil {
		s.logger.WarnContext(ctx, "sign-in answer rejected", "provider", p.Name(), "err", err)
		return Completed{Outcome: Failed, Link: link, ReturnTo: f.ReturnTo}, s.store.DeleteFlow(ctx, f.ID)
	}
	ext.Handle = domain.SuggestDisplayName(ext.Handle) // no hidden characters, and not too long to show
	if link {
		return s.completeLink(ctx, f, state, ext, now, in.OldSession)
	}
	if ext.Name == "" && f.InviteID != nil {
		ext.Name = s.findName(ctx, p, ext.Subject)
	}

	done := Completed{ReturnTo: f.ReturnTo}
	err = s.store.InTx(ctx, func(st Store) error {
		// The same answer may arrive twice at once (a double load): only the first one counts.
		if cur, err := st.FlowByState(ctx, token.Hash(state), now, true); errors.Is(err, ErrNotFound) ||
			err == nil && cur.Subject != "" {
			done.Outcome = Expired
			return nil
		} else if err != nil {
			return err
		}
		acct, err := st.AccountByLogin(ctx, p.Name(), ext.Subject)
		switch {
		case err == nil:
			if err := st.TouchLogin(ctx, p.Name(), ext, now); err != nil {
				return err
			}
			if err := st.DeleteFlow(ctx, f.ID); err != nil {
				return err
			}
			done.Outcome = SignedIn
			done.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
			return err
		case !errors.Is(err, ErrNotFound):
			return err
		case f.InviteID == nil:
			done.Outcome = NoAccount
			return st.DeleteFlow(ctx, f.ID)
		}

		inv, err := st.InviteByID(ctx, *f.InviteID)
		if errors.Is(err, ErrNotFound) || err == nil && inv.Status(now) != domain.InviteActive {
			done.Outcome = InviteGone
			return st.DeleteFlow(ctx, f.ID)
		}
		if err != nil {
			return err
		}
		done.Outcome = NeedsSignUp
		done.SignUpExpiresAt = now.Add(signUpLifetime)
		return st.SetFlowIdentity(ctx, f.ID, ext, done.SignUpExpiresAt)
	})
	if err != nil {
		return Completed{}, err
	}
	return done, nil
}

// PendingSignUp is what the sign-up form starts from.
type PendingSignUp struct {
	Provider    string
	Username    string // a suggestion, maybe ""
	DisplayName string // a suggestion, maybe ""
}

// PendingSignUp returns the sign-up waiting for this browser's state.
func (s *Service) PendingSignUp(ctx context.Context, state string) (PendingSignUp, error) {
	f, err := s.store.FlowByState(ctx, token.Hash(state), s.now(), false)
	if errors.Is(err, ErrNotFound) || err == nil && (f.Subject == "" || f.InviteID == nil) {
		return PendingSignUp{}, apperr.New(apperr.Gone, msgSignUpGone)
	}
	if err != nil {
		return PendingSignUp{}, err
	}
	return PendingSignUp{
		Provider:    f.Provider,
		Username:    cmp.Or(domain.SuggestUsername(f.Handle), domain.SuggestUsername(f.Name)),
		DisplayName: domain.SuggestDisplayName(f.Name),
	}, nil
}

// SignedUp is a new account, signed in.
type SignedUp struct {
	Account  Account
	Session  NewSession
	ReturnTo string
}

// SignUp is the sign-up form, sent from the browser that holds the sign-in state.
type SignUp struct {
	State       string
	OldSession  string // the browser's current session, which the new one replaces
	Username    string
	DisplayName string
}

// SignUp creates the account for the sign-up waiting for this browser's state. In one transaction it
// counts the invite's use, creates the account and its login, makes it an admin if the invite says
// so, records the event and signs it in. If the login got an account meanwhile (the same person
// signing up on two devices), it signs in to that one and uses no invite.
func (s *Service) SignUp(ctx context.Context, in SignUp) (SignedUp, error) {
	state, username := in.State, in.Username
	if err := domain.CheckUsername(username); err != nil {
		return SignedUp{}, apperr.New(apperr.Invalid, err.Error())
	}
	displayName, err := domain.CleanDisplayName(in.DisplayName)
	if err != nil {
		return SignedUp{}, apperr.New(apperr.Invalid, err.Error())
	}
	now := s.now()
	var out SignedUp
	err = s.store.InTx(ctx, func(st Store) error {
		f, err := st.FlowByState(ctx, token.Hash(state), now, true)
		if errors.Is(err, ErrNotFound) || err == nil && (f.Subject == "" || f.InviteID == nil) {
			return apperr.New(apperr.Gone, msgSignUpGone)
		}
		if err != nil {
			return err
		}
		switch acct, err := st.AccountByLogin(ctx, f.Provider, f.Subject); {
		case err == nil:
			if err := st.TouchLogin(ctx, f.Provider, f.External, now); err != nil {
				return err
			}
			if err := st.DeleteFlow(ctx, f.ID); err != nil {
				return err
			}
			out = SignedUp{Account: acct, ReturnTo: f.ReturnTo}
			out.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
			return err
		case !errors.Is(err, ErrNotFound):
			return err
		}
		used, err := st.UseInvite(ctx, *f.InviteID, now)
		if errors.Is(err, ErrNotFound) {
			return apperr.New(apperr.Gone, msgInviteGone)
		}
		if err != nil {
			return err
		}
		acct, err := st.CreateAccount(ctx, NewAccount{
			Username: username, DisplayName: displayName, InvitedBy: used.CreatedBy, InviteID: f.InviteID,
		})
		if errors.Is(err, ErrUsernameTaken) {
			return apperr.New(apperr.Conflict, msgTaken)
		}
		if err != nil {
			return err
		}
		err = st.CreateLogin(ctx, f.Provider, f.External, acct.ID)
		if errors.Is(err, ErrLoginTaken) {
			// Another device signed this login up at the very same moment.
			return apperr.New(apperr.Gone, "This sign-in belongs to an account already. Sign in instead.")
		}
		if err != nil {
			return err
		}
		if used.GrantsAdmin {
			if err := st.GrantAdmin(ctx, acct.ID, nil); err != nil {
				return err
			}
			acct.Admin = true
		}
		if err := st.AccountCreated(ctx, AccountCreated{AccountID: acct.ID, InviteID: *f.InviteID}); err != nil {
			return err
		}
		if err := st.DeleteFlow(ctx, f.ID); err != nil {
			return err
		}
		out = SignedUp{Account: acct, ReturnTo: f.ReturnTo}
		out.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
		return err
	})
	if err != nil {
		return SignedUp{}, err
	}
	return out, nil
}
