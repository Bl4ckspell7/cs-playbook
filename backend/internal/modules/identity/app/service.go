// Package app holds the identity module's use cases: signing in and up, sessions, invites and the
// first admin. It defines the ports its adapters implement.
package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"sync"
	"time"
)

// How long things last.
const (
	SessionLifetime = 30 * 24 * time.Hour
	// A session is extended when it is used, at most this often, so reads don't each write.
	sessionRefresh = 24 * time.Hour
	// A sign-in at the provider and the sign-up form that may follow.
	flowLifetime   = 10 * time.Minute
	signUpLifetime = 30 * time.Minute
	// BootstrapLifetime is how long the bootstrap command's link works.
	BootstrapLifetime = time.Hour
)

// Words for the user, shared by several use cases.
const (
	msgNotSignedIn  = "Not signed in."
	msgInviteGone   = "This invite is not valid any more. Ask for a new one."
	msgSignUpGone   = "This sign-up has expired. Start again from your invite link."
	msgNoSuchMethod = "There is no such sign-in method."
	msgTaken        = "This username is taken."
)

// Options configures a Service.
type Options struct {
	Store     Store
	Providers []LoginProvider
	// Hasher turns password sign-in on; nil leaves it off.
	Hasher PasswordHasher
	// Common is the list of common passwords sign-up refuses; nil refuses none.
	Common CommonPasswords
	// PublicURL is the origin people open the app at, such as https://cs.example.org.
	PublicURL string
	Logger    *slog.Logger
	Now       func() time.Time // nil means time.Now
}

// Service runs the identity use cases.
type Service struct {
	store     Store
	providers map[string]LoginProvider
	hasher    PasswordHasher
	common    CommonPasswords
	publicURL string
	logger    *slog.Logger
	now       func() time.Time

	dummyMu sync.Mutex
	dummy   string // see dummyHash
}

// New returns a Service. Two providers with the same name, or one named like password sign-in, are an
// error.
func New(o Options) (*Service, error) {
	if _, err := url.Parse(o.PublicURL); err != nil || o.PublicURL == "" {
		return nil, errors.New("identity: the public URL is missing or invalid")
	}
	s := &Service{
		store:     o.Store,
		providers: map[string]LoginProvider{},
		hasher:    o.Hasher,
		common:    o.Common,
		publicURL: o.PublicURL,
		logger:    o.Logger,
		now:       o.Now,
	}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}
	if s.now == nil {
		s.now = time.Now
	}
	for _, p := range o.Providers {
		if _, dup := s.providers[p.Name()]; dup || p.Name() == PasswordMethod {
			return nil, fmt.Errorf("identity: two sign-in methods named %q", p.Name())
		}
		s.providers[p.Name()] = p
	}
	return s, nil
}

// Methods lists the names of the sign-in methods, sorted.
func (s *Service) Methods() []string {
	names := make([]string, 0, len(s.providers))
	for name := range s.providers {
		names = append(names, name)
	}
	if s.hasher != nil {
		names = append(names, PasswordMethod)
	}
	slices.Sort(names)
	return names
}

// Now returns the service's time, the one invite statuses are decided at.
func (s *Service) Now() time.Time { return s.now() }

// callback is the provider's way back to us.
func (s *Service) callback(provider string) *url.URL {
	u, _ := url.Parse(s.publicURL + "/auth/" + url.PathEscape(provider) + "/callback") // checked in New
	return u
}
