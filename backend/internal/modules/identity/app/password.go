package app

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// PasswordMethod is password sign-in's name among the sign-in methods.
const PasswordMethod = "password"

// How long a reset link works, and how long the record of spent and expired ones is kept.
const (
	ResetLifetime = 24 * time.Hour
	resetKept     = 30 * 24 * time.Hour
)

// The answers to failed attempts. They never tell whether the username exists.
const (
	msgWrongPassword = "Wrong username or password."
	msgWrongCode     = "Wrong username or recovery code."
	msgTooMany       = "Too many failed attempts. Wait a little, then try again."
	msgResetGone     = "This link is not valid any more. Ask an admin for a new one."
)

// normalize brings a password to NFKC, so the same characters typed on any keyboard or system make
// the same password.
func normalize(password string) string { return norm.NFKC.String(password) }

func (s *Service) passwordsOn() error {
	if s.hasher == nil {
		return apperr.New(apperr.NotFound, msgNoSuchMethod)
	}
	return nil
}

// invalid turns a broken rule into the failure the user sees.
func invalid(err error) error {
	var re *domain.RuleError
	if errors.As(err, &re) {
		return apperr.Coded(apperr.Invalid, re.Code, re.Message)
	}
	return apperr.New(apperr.Invalid, err.Error())
}

func (s *Service) checkPassword(password, username string) error {
	var common func(string) bool
	if s.common != nil {
		common = s.common.Contains
	}
	if err := domain.CheckPassword(password, username, common); err != nil {
		return invalid(err)
	}
	return nil
}

// newRecoveryCodes returns fresh codes as they are shown, and their hashes as they are stored.
func newRecoveryCodes() (codes []string, hashes [][]byte) {
	for range domain.RecoveryCodes {
		code := domain.NewRecoveryCode()
		stored, _ := domain.NormalizeRecoveryCode(code)
		codes = append(codes, code)
		hashes = append(hashes, token.Hash(stored))
	}
	return codes, hashes
}

// dummyHash is the hash of a password nobody knows. Verifying against it when there is no account,
// or no password, makes that answer take as long as a wrong password.
func (s *Service) dummyHash(ctx context.Context) (string, error) {
	s.dummyMu.Lock()
	defer s.dummyMu.Unlock()
	if s.dummy == "" {
		h, err := s.hasher.Hash(ctx, token.New(token.Long))
		if err != nil {
			return "", err
		}
		s.dummy = h
	}
	return s.dummy, nil
}

// verify checks password against hash, or against the dummy hash when hash is empty.
func (s *Service) verify(ctx context.Context, password, hash string) (ok, outdated bool, err error) {
	if hash != "" {
		return s.hasher.Verify(ctx, password, hash)
	}
	dummy, err := s.dummyHash(ctx)
	if err != nil {
		return false, false, err
	}
	_, _, err = s.hasher.Verify(ctx, password, dummy)
	return false, false, err
}

// throttleKey is one thing failed attempts count against.
type throttleKey struct {
	name  string
	limit domain.Limit
}

// throttleKeys are the username as typed, whether or not it exists, and the address the attempt comes
// from; an IPv6 address by its /64, which one household or server usually holds whole. The username
// comes first: every caller locks the keys in the same order.
func throttleKeys(username string, ip netip.Addr) []throttleKey {
	keys := []throttleKey{{name: "user:" + strings.ToLower(normalize(username)), limit: domain.UsernameLimit}}
	if ip = ip.Unmap().WithZone(""); ip.IsValid() {
		name := "ip:" + ip.String()
		if ip.Is6() {
			p, _ := ip.Prefix(64)
			name = "net:" + p.String()
		}
		keys = append(keys, throttleKey{name: name, limit: domain.AddressLimit})
	}
	return keys
}

// errBlocked rolls back the counts of an attempt that a blocked key refused.
var errBlocked = errors.New("identity: blocked")

// attempt counts an attempt against every key before its password or code is checked: the rows stay
// locked while it counts, so parallel attempts take turns and each sees the ones before. While a key
// is blocked it refuses, and counts nothing. An attempt past a key's free ones blocks the key for the
// ones after it; started is the longest such block.
func (s *Service) attempt(ctx context.Context, keys []throttleKey) (started time.Duration, err error) {
	now := s.now()
	resetBefore := now.Add(-domain.ThrottleWindow)
	if err := s.store.SweepThrottles(ctx, now, resetBefore); err != nil {
		return 0, err
	}
	var blocked time.Time
	err = s.store.InTx(ctx, func(st Store) error {
		for _, k := range keys {
			n, until, err := st.CountAttempt(ctx, k.name, now, resetBefore)
			if err != nil {
				return err
			}
			if until != nil && until.After(now) {
				if until.After(blocked) {
					blocked = *until
				}
				continue
			}
			if d := k.limit.Block(n); d > 0 {
				if err := st.Block(ctx, k.name, now.Add(d)); err != nil {
					return err
				}
				started = max(started, d)
			}
		}
		if !blocked.IsZero() {
			return errBlocked
		}
		return nil
	})
	if errors.Is(err, errBlocked) {
		return 0, apperr.Wait(blocked.Sub(now), msgTooMany)
	}
	return started, err
}

// settle takes a successful attempt back: the username's count goes, the address's loses this one.
// It runs first in the transaction that signs in, so every transaction locks the throttle rows before
// the password's.
func settle(ctx context.Context, st Store, keys []throttleKey, now time.Time) error {
	if err := st.ClearThrottle(ctx, keys[0].name); err != nil {
		return err
	}
	for _, k := range keys[1:] {
		if err := st.ForgiveAttempt(ctx, k.name, now); err != nil {
			return err
		}
	}
	return nil
}

// refused is the answer to a failed attempt: wrong, or TooMany when the attempt started a block.
func refused(started time.Duration, wrong error) error {
	if started > 0 {
		return apperr.Wait(started, msgTooMany)
	}
	return wrong
}

// PasswordSignIn is a sign-in with username and password.
type PasswordSignIn struct {
	Username   string
	Password   string
	ClientIP   netip.Addr // where the attempt comes from, for the throttle; may be invalid
	OldSession string     // the browser's current session, which the new one replaces
}

// PasswordSignedIn is an account with a new session.
type PasswordSignedIn struct {
	Account Account
	Session NewSession
}

// SignInWithPassword signs in with a username and password. Whatever is wrong, an unknown username,
// an account without a password or a wrong password, it answers the same, after the same work.
func (s *Service) SignInWithPassword(ctx context.Context, in PasswordSignIn) (PasswordSignedIn, error) {
	if err := s.passwordsOn(); err != nil {
		return PasswordSignedIn{}, err
	}
	keys := throttleKeys(in.Username, in.ClientIP)
	started, err := s.attempt(ctx, keys)
	if err != nil {
		return PasswordSignedIn{}, err
	}
	acct, hash, err := s.passwordOf(ctx, in.Username)
	if err != nil {
		return PasswordSignedIn{}, err
	}
	password := normalize(in.Password)
	ok, outdated, err := s.verify(ctx, password, hash)
	if err != nil {
		return PasswordSignedIn{}, err
	}
	wrong := apperr.New(apperr.Unauthenticated, msgWrongPassword)
	if !ok {
		return PasswordSignedIn{}, refused(started, wrong)
	}
	var rehash string
	if outdated {
		if rehash, err = s.hasher.Hash(ctx, password); err != nil {
			return PasswordSignedIn{}, err
		}
	}
	now := s.now()
	out := PasswordSignedIn{Account: acct}
	err = s.store.InTx(ctx, func(st Store) error {
		if err := settle(ctx, st, keys, now); err != nil {
			return err
		}
		used, err := st.PasswordUsed(ctx, acct.ID, now, hash, rehash)
		if err != nil {
			return err
		}
		if !used {
			return wrong // a recovery or reset changed the password while this one was checked
		}
		out.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
		return err
	})
	if errors.Is(err, wrong) {
		return PasswordSignedIn{}, refused(started, wrong)
	}
	if err != nil {
		return PasswordSignedIn{}, err
	}
	return out, nil
}

// passwordOf returns the account with username and its password hash. The hash is empty when there is
// no such account or it has no password.
func (s *Service) passwordOf(ctx context.Context, username string) (Account, string, error) {
	acct, err := s.store.AccountByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		return Account{}, "", nil
	}
	if err != nil {
		return Account{}, "", err
	}
	hash, err := s.store.PasswordHash(ctx, acct.ID)
	if errors.Is(err, ErrNotFound) {
		return acct, "", nil
	}
	return acct, hash, err
}

// PasswordSignUp is a sign-up with an invite code and a password.
type PasswordSignUp struct {
	Invite      string
	Username    string
	DisplayName string
	Password    string
	OldSession  string
}

// PasswordSet is an account whose password was just set: signed in, with recovery codes that are
// shown this once.
type PasswordSet struct {
	Account       Account
	Session       NewSession
	RecoveryCodes []string
}

// SignUpWithPassword creates an account with a password through an invite, in one transaction like
// SignUp: the invite's use, the account, its password and recovery codes, an admin row if the invite
// grants it, the event and the session.
func (s *Service) SignUpWithPassword(ctx context.Context, in PasswordSignUp) (PasswordSet, error) {
	if err := s.passwordsOn(); err != nil {
		return PasswordSet{}, err
	}
	if err := domain.CheckUsername(in.Username); err != nil {
		return PasswordSet{}, invalid(err)
	}
	displayName, err := domain.CleanDisplayName(in.DisplayName)
	if err != nil {
		return PasswordSet{}, invalid(err)
	}
	password := normalize(in.Password)
	if err := s.checkPassword(password, in.Username); err != nil {
		return PasswordSet{}, err
	}
	now := s.now()
	// A dead invite shouldn't cost a slow hash.
	inv, err := s.store.InviteByCode(ctx, token.Hash(in.Invite))
	if errors.Is(err, ErrNotFound) || err == nil && inv.Status(now) != domain.InviteActive {
		return PasswordSet{}, apperr.New(apperr.Gone, msgInviteGone)
	}
	if err != nil {
		return PasswordSet{}, err
	}
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return PasswordSet{}, err
	}
	codes, hashes := newRecoveryCodes()
	out := PasswordSet{RecoveryCodes: codes}
	err = s.store.InTx(ctx, func(st Store) error {
		used, err := st.UseInvite(ctx, inv.ID, now)
		if errors.Is(err, ErrNotFound) {
			return apperr.New(apperr.Gone, msgInviteGone)
		}
		if err != nil {
			return err
		}
		acct, err := st.CreateAccount(ctx, NewAccount{
			Username: in.Username, DisplayName: displayName, InvitedBy: used.CreatedBy, InviteID: &inv.ID,
		})
		if errors.Is(err, ErrUsernameTaken) {
			return apperr.New(apperr.Conflict, msgTaken)
		}
		if err != nil {
			return err
		}
		if err := st.SetPassword(ctx, acct.ID, hash, now); err != nil {
			return err
		}
		if err := st.ReplaceRecoveryCodes(ctx, acct.ID, hashes, now); err != nil {
			return err
		}
		if used.GrantsAdmin {
			if err := st.GrantAdmin(ctx, acct.ID, nil); err != nil {
				return err
			}
			acct.Admin = true
		}
		if err := st.AccountCreated(ctx, AccountCreated{AccountID: acct.ID, InviteID: inv.ID}); err != nil {
			return err
		}
		out.Account = acct
		out.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
		return err
	})
	if err != nil {
		return PasswordSet{}, err
	}
	return out, nil
}

// Recovery is a lost password replaced with the help of a recovery code.
type Recovery struct {
	Username   string
	Code       string
	Password   string // the new one
	ClientIP   netip.Addr
	OldSession string
}

// Recovered is an account that got its new password: signed in, with the codes it has left.
type Recovered struct {
	Account   Account
	Session   NewSession
	CodesLeft int
}

// Recover sets a new password with a recovery code, which is used up. Every session of the account
// ends: whoever had the old password is signed out. It is throttled and answered like a sign-in.
func (s *Service) Recover(ctx context.Context, in Recovery) (Recovered, error) {
	if err := s.passwordsOn(); err != nil {
		return Recovered{}, err
	}
	// A new password that breaks a rule is no attempt at the code.
	password := normalize(in.Password)
	if err := s.checkPassword(password, in.Username); err != nil {
		return Recovered{}, err
	}
	keys := throttleKeys(in.Username, in.ClientIP)
	started, err := s.attempt(ctx, keys)
	if err != nil {
		return Recovered{}, err
	}
	// Every attempt pays for the hash, so a wrong code takes as long as a right one.
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return Recovered{}, err
	}
	acct, err := s.store.AccountByUsername(ctx, in.Username)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Recovered{}, err
	}
	code, _ := domain.NormalizeRecoveryCode(in.Code) // a code that can't be one matches nothing
	now := s.now()
	wrong := apperr.New(apperr.Unauthenticated, msgWrongCode)
	out := Recovered{Account: acct}
	err = s.store.InTx(ctx, func(st Store) error {
		if err := settle(ctx, st, keys, now); err != nil {
			return err
		}
		// For an unknown username acct.ID is the zero UUID, which has no codes.
		ok, err := st.UseRecoveryCode(ctx, acct.ID, token.Hash(code), now)
		if err != nil {
			return err
		}
		if !ok {
			return wrong
		}
		if err := st.SetPassword(ctx, acct.ID, hash, now); err != nil {
			return err
		}
		if err := st.DeleteSessionsOf(ctx, acct.ID); err != nil {
			return err
		}
		if out.CodesLeft, err = st.RecoveryCodesLeft(ctx, acct.ID); err != nil {
			return err
		}
		out.Session, err = s.newSession(ctx, st, acct.ID, now, in.OldSession)
		return err
	})
	if errors.Is(err, wrong) {
		return Recovered{}, refused(started, wrong)
	}
	if err != nil {
		return Recovered{}, err
	}
	return out, nil
}

// CreatePasswordReset makes a link that lets the account's owner set a new password: once, within
// ResetLifetime. It ends the account's earlier open links. by is the admin who asked for it; nil for
// the reset-password command.
func (s *Service) CreatePasswordReset(ctx context.Context, username string, by *uuid.UUID) (link string, expires time.Time, err error) {
	acct, err := s.store.AccountByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		return "", time.Time{}, apperr.New(apperr.NotFound, fmt.Sprintf("There is no account %q.", username))
	}
	if err != nil {
		return "", time.Time{}, err
	}
	now := s.now()
	tok := token.New(token.Short)
	expires = now.Add(ResetLifetime)
	err = s.store.InTx(ctx, func(st Store) error {
		return st.CreatePasswordReset(ctx, token.Hash(tok),
			NewPasswordReset{AccountID: acct.ID, CreatedBy: by, ExpiresAt: expires}, now, now.Add(-resetKept))
	})
	if err != nil {
		return "", time.Time{}, err
	}
	// In the fragment, the token never reaches a server's access log or another site's Referer.
	return s.publicURL + "/reset#" + tok, expires, nil
}

// CheckPasswordReset returns a link that still works, for the page it opens.
func (s *Service) CheckPasswordReset(ctx context.Context, tok string) (PasswordReset, error) {
	r, err := s.store.PasswordResetByToken(ctx, token.Hash(tok), false)
	if errors.Is(err, ErrNotFound) || err == nil && !r.Usable(s.now()) {
		return PasswordReset{}, apperr.New(apperr.Gone, msgResetGone)
	}
	return r, err
}

// NewPassword is a password set through a reset link.
type NewPassword struct {
	Token      string
	Password   string
	OldSession string
}

// ResetPassword sets the password through a reset link, which is used up. The account gets new
// recovery codes in place of its old ones, and every session of it ends. An account that had no
// password gets one.
func (s *Service) ResetPassword(ctx context.Context, in NewPassword) (PasswordSet, error) {
	if err := s.passwordsOn(); err != nil {
		return PasswordSet{}, err
	}
	r, err := s.CheckPasswordReset(ctx, in.Token)
	if err != nil {
		return PasswordSet{}, err
	}
	password := normalize(in.Password)
	if err := s.checkPassword(password, r.Username); err != nil {
		return PasswordSet{}, err
	}
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return PasswordSet{}, err
	}
	codes, hashes := newRecoveryCodes()
	now := s.now()
	out := PasswordSet{RecoveryCodes: codes}
	err = s.store.InTx(ctx, func(st Store) error {
		r, err := st.PasswordResetByToken(ctx, token.Hash(in.Token), true)
		if errors.Is(err, ErrNotFound) || err == nil && !r.Usable(now) {
			return apperr.New(apperr.Gone, msgResetGone)
		}
		if err != nil {
			return err
		}
		if err := st.UsePasswordReset(ctx, r.ID, now); err != nil {
			return err
		}
		// The throttle row before the password's, as in every transaction.
		if err := st.ClearThrottle(ctx, throttleKeys(r.Username, netip.Addr{})[0].name); err != nil {
			return err
		}
		if err := st.SetPassword(ctx, r.AccountID, hash, now); err != nil {
			return err
		}
		if err := st.ReplaceRecoveryCodes(ctx, r.AccountID, hashes, now); err != nil {
			return err
		}
		if err := st.DeleteSessionsOf(ctx, r.AccountID); err != nil {
			return err
		}
		if out.Account, err = st.AccountByID(ctx, r.AccountID); err != nil {
			return err
		}
		out.Session, err = s.newSession(ctx, st, r.AccountID, now, in.OldSession)
		return err
	})
	if err != nil {
		return PasswordSet{}, err
	}
	return out, nil
}
