// Package actor carries who is making a request, so every module's use cases can check it without
// knowing how the identity module signs people in.
package actor

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

// RecentSignIn is how long after signing in a session may make the changes that hurt most in the
// wrong hands, such as changing the sign-in methods or deleting a team. A stolen session cookie is
// usually older.
const RecentSignIn = 10 * time.Minute

// CodeSignInAgain is the code of the failure when the sign-in isn't recent.
const CodeSignInAgain = "sign-in-again"

// Actor is the signed-in account behind a request. The zero Actor is a visitor.
type Actor struct {
	AccountID uuid.UUID
	Admin     bool
	// SignedInAt is when this session signed in, for the changes that need a recent sign-in.
	SignedInAt time.Time
}

// SignedIn reports whether the actor is an account rather than a visitor.
func (a Actor) SignedIn() bool { return a.AccountID != uuid.Nil }

// RequireSignIn fails for a visitor.
func (a Actor) RequireSignIn() error {
	if !a.SignedIn() {
		return apperr.New(apperr.Unauthenticated, "Not signed in.")
	}
	return nil
}

// RequireRecent fails unless the actor signed in within RecentSignIn before now. detail tells the user
// what to sign in again for.
func (a Actor) RequireRecent(now time.Time, detail string) error {
	if err := a.RequireSignIn(); err != nil {
		return err
	}
	if now.Sub(a.SignedInAt) > RecentSignIn {
		return apperr.Coded(apperr.Forbidden, CodeSignInAgain, detail)
	}
	return nil
}

// RecentFor is how much longer RequireRecent passes; 0 when the actor must sign in again first.
func (a Actor) RecentFor(now time.Time) time.Duration {
	return max(0, a.SignedInAt.Add(RecentSignIn).Sub(now))
}

type key struct{}

// With returns ctx carrying a.
func With(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, key{}, a)
}

// From returns the actor in ctx, a visitor when there is none.
func From(ctx context.Context) Actor {
	a, _ := ctx.Value(key{}).(Actor)
	return a
}
