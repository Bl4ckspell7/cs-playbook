// Package actor carries who is making a request, so every module's use cases can check it without
// knowing how the identity module signs people in.
package actor

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Actor is the signed-in account behind a request. The zero Actor is a visitor.
type Actor struct {
	AccountID uuid.UUID
	Admin     bool
	// SignedInAt is when this session signed in, for the changes that need a recent sign-in.
	SignedInAt time.Time
}

// SignedIn reports whether the actor is an account rather than a visitor.
func (a Actor) SignedIn() bool { return a.AccountID != uuid.Nil }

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
