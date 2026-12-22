package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// newSession creates a session for account and ends old, the one the browser had before, so a
// sign-in never leaves a stray session behind.
func (s *Service) newSession(ctx context.Context, st Store, account uuid.UUID, now time.Time, old string) (NewSession, error) {
	if old != "" {
		if err := st.DeleteSession(ctx, token.Hash(old)); err != nil {
			return NewSession{}, err
		}
	}
	ns := NewSession{Token: token.New(token.Long), ExpiresAt: now.Add(SessionLifetime)}
	if err := st.CreateSession(ctx, token.Hash(ns.Token), account, now, ns.ExpiresAt); err != nil {
		return NewSession{}, err
	}
	return ns, nil
}

// Authenticated is the actor behind a valid session.
type Authenticated struct {
	Actor actor.Actor
	// Extended is set when the session got a new expiry, which the cookie must follow.
	Extended  bool
	ExpiresAt time.Time
}

// Authenticate resolves a session token. ok is false for an unknown or expired one.
func (s *Service) Authenticate(ctx context.Context, sessionToken string) (auth Authenticated, ok bool, err error) {
	if sessionToken == "" {
		return Authenticated{}, false, nil
	}
	now := s.now()
	sess, err := s.store.SessionByToken(ctx, token.Hash(sessionToken), now)
	if errors.Is(err, ErrNotFound) {
		return Authenticated{}, false, nil
	}
	if err != nil {
		return Authenticated{}, false, err
	}
	auth = Authenticated{
		Actor:     actor.Actor{AccountID: sess.AccountID, Admin: sess.Admin, SignedInAt: sess.SignedInAt},
		ExpiresAt: sess.ExpiresAt,
	}
	if now.Sub(sess.LastSeenAt) >= sessionRefresh {
		auth.Extended, auth.ExpiresAt = true, now.Add(SessionLifetime)
		if err := s.store.ExtendSession(ctx, sess.ID, now, auth.ExpiresAt); err != nil {
			return Authenticated{}, false, err
		}
	}
	return auth, true, nil
}

// SignOut ends the session behind sessionToken.
func (s *Service) SignOut(ctx context.Context, sessionToken string) error {
	return s.store.DeleteSession(ctx, token.Hash(sessionToken))
}

// Me returns the actor's account.
func (s *Service) Me(ctx context.Context, a actor.Actor) (Account, error) {
	if !a.SignedIn() {
		return Account{}, apperr.New(apperr.Unauthenticated, msgNotSignedIn)
	}
	acct, err := s.store.AccountByID(ctx, a.AccountID)
	if errors.Is(err, ErrNotFound) {
		return Account{}, apperr.New(apperr.Unauthenticated, msgNotSignedIn)
	}
	return acct, err
}
