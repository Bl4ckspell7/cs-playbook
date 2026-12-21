package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// InviteStatus says whether an invite can still be used, and if not, why.
type InviteStatus string

// The statuses, in the order they are decided: a revoked invite is revoked even when it has expired
// since.
const (
	InviteActive  InviteStatus = "active"
	InviteRevoked InviteStatus = "revoked"
	InviteUsedUp  InviteStatus = "used"
	InviteExpired InviteStatus = "expired"
)

// InviteLifetimes are the days an admin can make an invite last.
var InviteLifetimes = []int{1, 7, 30}

// The other limits of an invite.
const (
	InviteMaxUses = 50 // sign-ups
	InviteNoteMax = 80 // characters
)

// InviteState is what decides an invite's status.
type InviteState struct {
	MaxUses   int
	Uses      int
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// Status returns the invite's status at now.
func (s InviteState) Status(now time.Time) InviteStatus {
	switch {
	case s.RevokedAt != nil:
		return InviteRevoked
	case s.Uses >= s.MaxUses:
		return InviteUsedUp
	case !now.Before(s.ExpiresAt):
		return InviteExpired
	default:
		return InviteActive
	}
}

// CheckNewInvite checks an admin's choices for a new invite and returns the trimmed note.
func CheckNewInvite(days, maxUses int, note string) (string, error) {
	if !slices.Contains(InviteLifetimes, days) {
		return "", broken("expiresInDays", "An invite lasts 1, 7 or 30 days.")
	}
	if maxUses < 1 || maxUses > InviteMaxUses {
		return "", broken("maxUses", "An invite takes 1 to 50 sign-ups.")
	}
	note = strings.TrimSpace(note)
	if strings.ContainsFunc(note, hidden) {
		return "", broken("note", "The note contains characters that can't be shown.")
	}
	if utf8.RuneCountInString(note) > InviteNoteMax {
		return "", broken("note", "Keep the note to 80 characters.")
	}
	return note, nil
}
