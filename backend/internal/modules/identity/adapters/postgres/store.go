// Package postgres keeps the identity module's data in Postgres, schema identity.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres/identitydb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

// Store implements app.Store.
type Store struct {
	pool      *pgxpool.Pool
	q         *identitydb.Queries
	tx        pgx.Tx // set inside InTx
	publisher *events.Publisher
}

var _ app.Store = (*Store)(nil)

// New returns a store on pool that records events through publisher.
func New(pool *pgxpool.Pool, publisher *events.Publisher) *Store {
	return &Store{pool: pool, q: identitydb.New(pool), publisher: publisher}
}

// InTx runs fn in a transaction, or in the current one when there is one.
func (s *Store) InTx(ctx context.Context, fn func(app.Store) error) error {
	if s.tx != nil {
		return fn(s)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(&Store{pool: s.pool, q: identitydb.New(tx), tx: tx, publisher: s.publisher})
	})
}

// notFound turns pgx's "no rows" into the app's.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return err
}

// The unique keys whose violation the app expects.
var taken = map[string]error{
	"account_username_key":       app.ErrUsernameTaken,
	"login_pkey":                 app.ErrLoginTaken,
	"login_account_provider_key": app.ErrProviderTaken,
}

func uniqueViolation(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		if mapped, ok := taken[pe.ConstraintName]; ok {
			return mapped
		}
	}
	return err
}

// AccountByID implements app.Store.
func (s *Store) AccountByID(ctx context.Context, id uuid.UUID) (app.Account, error) {
	r, err := s.q.AccountByID(ctx, id)
	if err != nil {
		return app.Account{}, notFound(err)
	}
	return app.Account{ID: r.ID, Username: r.Username, DisplayName: r.DisplayName, Admin: r.Admin, CreatedAt: r.CreatedAt}, nil
}

// AccountByLogin implements app.Store.
func (s *Store) AccountByLogin(ctx context.Context, provider, subject string) (app.Account, error) {
	r, err := s.q.AccountByLogin(ctx, identitydb.AccountByLoginParams{Provider: provider, Subject: subject})
	if err != nil {
		return app.Account{}, notFound(err)
	}
	return app.Account{ID: r.ID, Username: r.Username, DisplayName: r.DisplayName, Admin: r.Admin, CreatedAt: r.CreatedAt}, nil
}

// CreateAccount implements app.Store.
func (s *Store) CreateAccount(ctx context.Context, a app.NewAccount) (app.Account, error) {
	r, err := s.q.InsertAccount(ctx, identitydb.InsertAccountParams{
		Username: a.Username, DisplayName: a.DisplayName, InvitedBy: a.InvitedBy, InviteID: a.InviteID,
	})
	if err != nil {
		return app.Account{}, uniqueViolation(err)
	}
	return app.Account{ID: r.ID, Username: a.Username, DisplayName: a.DisplayName, CreatedAt: r.CreatedAt}, nil
}

// CreateLogin implements app.Store.
func (s *Store) CreateLogin(ctx context.Context, provider string, who app.External, account uuid.UUID) error {
	err := s.q.InsertLogin(ctx, identitydb.InsertLoginParams{
		Provider: provider, Subject: who.Subject, Handle: nullable(who.Handle), AccountID: account,
	})
	return uniqueViolation(err)
}

// TouchLogin implements app.Store.
func (s *Store) TouchLogin(ctx context.Context, provider string, who app.External, now time.Time) error {
	return s.q.TouchLogin(ctx, identitydb.TouchLoginParams{
		Now: now, Handle: nullable(who.Handle), Provider: provider, Subject: who.Subject,
	})
}

// LoginsOf implements app.Store.
func (s *Store) LoginsOf(ctx context.Context, account uuid.UUID) ([]app.Login, error) {
	rows, err := s.q.LoginsOf(ctx, account)
	if err != nil {
		return nil, err
	}
	out := make([]app.Login, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.Login{
			Provider: r.Provider, Subject: r.Subject, Handle: deref(r.Handle), LinkedAt: r.CreatedAt,
			LastUsedAt: r.LastUsedAt,
		})
	}
	return out, nil
}

// DeleteLogin implements app.Store.
func (s *Store) DeleteLogin(ctx context.Context, account uuid.UUID, provider string) (bool, error) {
	n, err := s.q.DeleteLogin(ctx, identitydb.DeleteLoginParams{AccountID: account, Provider: provider})
	return n > 0, err
}

// LockAccount implements app.Store.
func (s *Store) LockAccount(ctx context.Context, account uuid.UUID) error {
	if s.tx == nil {
		return errors.New("identity: LockAccount outside a transaction")
	}
	return s.q.LockAccount(ctx, account)
}

// GrantAdmin implements app.Store.
func (s *Store) GrantAdmin(ctx context.Context, account uuid.UUID, by *uuid.UUID) error {
	return s.q.InsertAdmin(ctx, identitydb.InsertAdminParams{AccountID: account, GrantedBy: by})
}

// AdminExists implements app.Store.
func (s *Store) AdminExists(ctx context.Context) (bool, error) {
	return s.q.AdminExists(ctx)
}

// AccountCreated implements app.Store.
func (s *Store) AccountCreated(ctx context.Context, e app.AccountCreated) error {
	if s.tx == nil {
		return errors.New("identity: AccountCreated outside a transaction")
	}
	_, err := s.publisher.Publish(ctx, s.tx, events.Event{Type: app.AccountCreatedEvent, Payload: e})
	return err
}

// CreateSession implements app.Store.
func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, account uuid.UUID, now, expires time.Time) error {
	if err := s.q.DeleteExpiredSessions(ctx, now); err != nil {
		return err
	}
	return s.q.InsertSession(ctx, identitydb.InsertSessionParams{
		TokenHash: tokenHash, AccountID: account, Now: now, ExpiresAt: expires,
	})
}

// SessionByToken implements app.Store.
func (s *Store) SessionByToken(ctx context.Context, tokenHash []byte, now time.Time) (app.Session, error) {
	r, err := s.q.SessionByToken(ctx, identitydb.SessionByTokenParams{TokenHash: tokenHash, Now: now})
	if err != nil {
		return app.Session{}, notFound(err)
	}
	return app.Session{
		ID: r.ID, AccountID: r.AccountID, Admin: r.Admin, SignedInAt: r.CreatedAt, LastSeenAt: r.LastSeenAt,
		ExpiresAt: r.ExpiresAt,
	}, nil
}

// ExtendSession implements app.Store.
func (s *Store) ExtendSession(ctx context.Context, id uuid.UUID, now, expires time.Time) error {
	return s.q.ExtendSession(ctx, identitydb.ExtendSessionParams{ID: id, Now: now, ExpiresAt: expires})
}

// DeleteSession implements app.Store.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	return s.q.DeleteSession(ctx, tokenHash)
}

// CreateFlow implements app.Store.
func (s *Store) CreateFlow(ctx context.Context, stateHash []byte, f app.Flow, now time.Time) error {
	if err := s.q.DeleteExpiredFlows(ctx, now); err != nil {
		return err
	}
	return s.q.InsertFlow(ctx, identitydb.InsertFlowParams{
		StateHash: stateHash, Provider: f.Provider, ReturnTo: f.ReturnTo, InviteID: f.InviteID,
		LinkAccountID: f.LinkAccount, Verifier: nullable(f.Verifier), Now: now, ExpiresAt: f.ExpiresAt,
	})
}

// FlowByState implements app.Store.
func (s *Store) FlowByState(ctx context.Context, stateHash []byte, now time.Time, lock bool) (app.Flow, error) {
	var r identitydb.FlowByStateRow
	var err error
	if lock {
		var lr identitydb.LockFlowByStateRow
		lr, err = s.q.LockFlowByState(ctx, identitydb.LockFlowByStateParams{StateHash: stateHash, Now: now})
		r = identitydb.FlowByStateRow(lr)
	} else {
		r, err = s.q.FlowByState(ctx, identitydb.FlowByStateParams{StateHash: stateHash, Now: now})
	}
	if err != nil {
		return app.Flow{}, notFound(err)
	}
	return app.Flow{
		ID: r.ID, Provider: r.Provider, ReturnTo: r.ReturnTo, InviteID: r.InviteID, LinkAccount: r.LinkAccountID,
		Verifier:  deref(r.Verifier),
		External:  app.External{Subject: deref(r.Subject), Name: deref(r.Name), Handle: deref(r.Handle)},
		ExpiresAt: r.ExpiresAt,
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// nullable is the inverse of deref: the empty string is NULL.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// SetFlowIdentity implements app.Store.
func (s *Store) SetFlowIdentity(ctx context.Context, id uuid.UUID, who app.External, expires time.Time) error {
	return s.q.SetFlowIdentity(ctx, identitydb.SetFlowIdentityParams{
		ID: id, Subject: nullable(who.Subject), Name: nullable(who.Name), Handle: nullable(who.Handle), ExpiresAt: expires,
	})
}

// DeleteFlow implements app.Store.
func (s *Store) DeleteFlow(ctx context.Context, id uuid.UUID) error {
	return s.q.DeleteFlow(ctx, id)
}

// CreateInvite implements app.Store.
func (s *Store) CreateInvite(ctx context.Context, codeHash []byte, i app.NewInvite, now time.Time) (uuid.UUID, error) {
	return s.q.InsertInvite(ctx, identitydb.InsertInviteParams{
		CodeHash: codeHash, Note: i.Note, GrantsAdmin: i.GrantsAdmin, MaxUses: int32(i.MaxUses), //nolint:gosec // at most domain.InviteMaxUses
		CreatedBy: i.CreatedBy, Now: now, ExpiresAt: i.ExpiresAt,
	})
}

func invite(r identitydb.ListInvitesRow) app.Invite {
	return app.Invite{
		ID: r.ID, Note: r.Note, GrantsAdmin: r.GrantsAdmin, MaxUses: int(r.MaxUses), Uses: int(r.Uses),
		CreatedByUsername: deref(r.CreatedByUsername), CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt,
		RevokedAt: r.RevokedAt,
	}
}

// InviteByCode implements app.Store.
func (s *Store) InviteByCode(ctx context.Context, codeHash []byte) (app.Invite, error) {
	r, err := s.q.InviteByCode(ctx, codeHash)
	if err != nil {
		return app.Invite{}, notFound(err)
	}
	return invite(identitydb.ListInvitesRow{ID: r.ID, Note: r.Note, GrantsAdmin: r.GrantsAdmin, MaxUses: r.MaxUses,
		Uses: r.Uses, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt, RevokedAt: r.RevokedAt}), nil
}

// InviteByID implements app.Store.
func (s *Store) InviteByID(ctx context.Context, id uuid.UUID) (app.Invite, error) {
	r, err := s.q.InviteByID(ctx, id)
	if err != nil {
		return app.Invite{}, notFound(err)
	}
	return invite(identitydb.ListInvitesRow{ID: r.ID, Note: r.Note, GrantsAdmin: r.GrantsAdmin, MaxUses: r.MaxUses,
		Uses: r.Uses, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt, RevokedAt: r.RevokedAt}), nil
}

// UseInvite implements app.Store.
func (s *Store) UseInvite(ctx context.Context, id uuid.UUID, now time.Time) (app.UsedInvite, error) {
	r, err := s.q.UseInvite(ctx, identitydb.UseInviteParams{ID: id, Now: now})
	if err != nil {
		return app.UsedInvite{}, notFound(err)
	}
	return app.UsedInvite{GrantsAdmin: r.GrantsAdmin, CreatedBy: r.CreatedBy}, nil
}

// ListInvites implements app.Store.
func (s *Store) ListInvites(ctx context.Context, now time.Time) ([]app.Invite, error) {
	rows, err := s.q.ListInvites(ctx, now)
	if err != nil {
		return nil, err
	}
	out := make([]app.Invite, 0, len(rows))
	for _, r := range rows {
		out = append(out, invite(r))
	}
	return out, nil
}

// RevokeInvite implements app.Store.
func (s *Store) RevokeInvite(ctx context.Context, id uuid.UUID, now time.Time) (bool, error) {
	n, err := s.q.RevokeInvite(ctx, identitydb.RevokeInviteParams{ID: id, Now: now})
	return n > 0, err
}

// LockBootstrap implements app.Store.
func (s *Store) LockBootstrap(ctx context.Context) error {
	if s.tx == nil {
		return errors.New("identity: LockBootstrap outside a transaction")
	}
	return s.q.LockBootstrap(ctx)
}

// RevokeBootstrapInvites implements app.Store.
func (s *Store) RevokeBootstrapInvites(ctx context.Context, now time.Time) error {
	return s.q.RevokeBootstrapInvites(ctx, now)
}

// AccountByUsername implements app.Store.
func (s *Store) AccountByUsername(ctx context.Context, username string) (app.Account, error) {
	r, err := s.q.AccountByUsername(ctx, username)
	if err != nil {
		return app.Account{}, notFound(err)
	}
	return app.Account{ID: r.ID, Username: r.Username, DisplayName: r.DisplayName, Admin: r.Admin, CreatedAt: r.CreatedAt}, nil
}

// People implements app.Store.
func (s *Store) People(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]app.Person, error) {
	rows, err := s.q.PeopleByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]app.Person, len(rows))
	for _, r := range rows {
		out[r.ID] = app.Person{Username: r.Username, DisplayName: r.DisplayName}
	}
	return out, nil
}

// PasswordHash implements app.Store.
func (s *Store) PasswordHash(ctx context.Context, account uuid.UUID) (string, error) {
	hash, err := s.q.PasswordHash(ctx, account)
	return hash, notFound(err)
}

// HasPassword implements app.Store.
func (s *Store) HasPassword(ctx context.Context, account uuid.UUID) (bool, error) {
	return s.q.HasPassword(ctx, account)
}

// SetPassword implements app.Store.
func (s *Store) SetPassword(ctx context.Context, account uuid.UUID, hash string, now time.Time) error {
	return s.q.SetPassword(ctx, identitydb.SetPasswordParams{AccountID: account, Hash: hash, Now: now})
}

// PasswordUsed implements app.Store.
func (s *Store) PasswordUsed(ctx context.Context, account uuid.UUID, now time.Time, verified, rehash string) (bool, error) {
	p := identitydb.PasswordUsedParams{AccountID: account, Now: now, Verified: verified}
	if rehash != "" {
		p.Rehash = &rehash
	}
	n, err := s.q.PasswordUsed(ctx, p)
	return n > 0, err
}

// ReplaceRecoveryCodes implements app.Store.
func (s *Store) ReplaceRecoveryCodes(ctx context.Context, account uuid.UUID, hashes [][]byte, now time.Time) error {
	return s.InTx(ctx, func(st app.Store) error {
		q := st.(*Store).q
		if err := q.DeleteRecoveryCodes(ctx, account); err != nil {
			return err
		}
		return q.InsertRecoveryCodes(ctx, identitydb.InsertRecoveryCodesParams{AccountID: account, CodeHashes: hashes, Now: now})
	})
}

// UseRecoveryCode implements app.Store.
func (s *Store) UseRecoveryCode(ctx context.Context, account uuid.UUID, hash []byte, now time.Time) (bool, error) {
	n, err := s.q.UseRecoveryCode(ctx, identitydb.UseRecoveryCodeParams{Now: &now, AccountID: account, CodeHash: hash})
	return n > 0, err
}

// RecoveryCodesLeft implements app.Store.
func (s *Store) RecoveryCodesLeft(ctx context.Context, account uuid.UUID) (int, error) {
	n, err := s.q.RecoveryCodesLeft(ctx, account)
	return int(n), err
}

// DeleteSessionsOf implements app.Store.
func (s *Store) DeleteSessionsOf(ctx context.Context, account uuid.UUID) error {
	return s.q.DeleteSessionsOf(ctx, account)
}

// DeleteOtherSessions implements app.Store.
func (s *Store) DeleteOtherSessions(ctx context.Context, account uuid.UUID, keep []byte) error {
	return s.q.DeleteOtherSessions(ctx, identitydb.DeleteOtherSessionsParams{AccountID: account, Keep: keep})
}

// CreatePasswordReset implements app.Store.
func (s *Store) CreatePasswordReset(ctx context.Context, tokenHash []byte, r app.NewPasswordReset, now, cutoff time.Time) error {
	return s.InTx(ctx, func(st app.Store) error {
		q := st.(*Store).q
		if err := q.DeleteOldPasswordResets(ctx, identitydb.DeleteOldPasswordResetsParams{AccountID: r.AccountID, Cutoff: cutoff}); err != nil {
			return err
		}
		return q.InsertPasswordReset(ctx, identitydb.InsertPasswordResetParams{
			TokenHash: tokenHash, AccountID: r.AccountID, CreatedBy: r.CreatedBy, Now: now, ExpiresAt: r.ExpiresAt,
		})
	})
}

// PasswordResetByToken implements app.Store.
func (s *Store) PasswordResetByToken(ctx context.Context, tokenHash []byte, lock bool) (app.PasswordReset, error) {
	var r identitydb.PasswordResetByTokenRow
	var err error
	if lock {
		var lr identitydb.LockPasswordResetByTokenRow
		lr, err = s.q.LockPasswordResetByToken(ctx, tokenHash)
		r = identitydb.PasswordResetByTokenRow(lr)
	} else {
		r, err = s.q.PasswordResetByToken(ctx, tokenHash)
	}
	if err != nil {
		return app.PasswordReset{}, notFound(err)
	}
	return app.PasswordReset{ID: r.ID, AccountID: r.AccountID, Username: r.Username, ExpiresAt: r.ExpiresAt, UsedAt: r.UsedAt}, nil
}

// UsePasswordReset implements app.Store.
func (s *Store) UsePasswordReset(ctx context.Context, id uuid.UUID, now time.Time) error {
	return s.q.UsePasswordReset(ctx, identitydb.UsePasswordResetParams{ID: id, Now: &now})
}

// SweepThrottles implements app.Store.
func (s *Store) SweepThrottles(ctx context.Context, now, resetBefore time.Time) error {
	return s.q.SweepThrottles(ctx, identitydb.SweepThrottlesParams{ResetBefore: resetBefore, Now: now})
}

// CountAttempt implements app.Store.
func (s *Store) CountAttempt(ctx context.Context, key string, now, resetBefore time.Time) (int, *time.Time, error) {
	r, err := s.q.CountAttempt(ctx, identitydb.CountAttemptParams{Key: key, Now: now, ResetBefore: resetBefore})
	return int(r.Attempts), r.BlockedUntil, err
}

// Block implements app.Store.
func (s *Store) Block(ctx context.Context, key string, until time.Time) error {
	return s.q.BlockKey(ctx, identitydb.BlockKeyParams{Key: key, Until: until})
}

// ForgiveAttempt implements app.Store.
func (s *Store) ForgiveAttempt(ctx context.Context, key string, now time.Time) error {
	if err := s.q.DeleteForgivenThrottle(ctx, identitydb.DeleteForgivenThrottleParams{Key: key, Now: now}); err != nil {
		return err
	}
	return s.q.ForgiveAttempt(ctx, key)
}

// ClearThrottle implements app.Store.
func (s *Store) ClearThrottle(ctx context.Context, key string) error {
	return s.q.ClearThrottle(ctx, key)
}
