package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// InviteLifetimes are the days a team invite can last, unless it lasts until someone ends it.
var InviteLifetimes = []int{1, 7, 30}

// The other limits of a team invite.
const (
	InviteUsesMax = 50 // unless it takes any number
	InviteNoteMax = 80 // characters
	// OpenInvitesMax is how many working invites a team can have.
	OpenInvitesMax = 20
)

// CheckInvite checks the choices for a new invite and returns the trimmed note. No days: it lasts
// until someone ends it; no uses: it takes any number.
func CheckInvite(days, uses *int, note string) (string, error) {
	if days != nil && !slices.Contains(InviteLifetimes, *days) {
		return "", broken("An invite lasts 1, 7 or 30 days, or until you end it.")
	}
	if uses != nil && (*uses < 1 || *uses > InviteUsesMax) {
		return "", broken("An invite takes 1 to 50 people, or any number.")
	}
	note = strings.TrimSpace(note)
	if strings.ContainsFunc(note, hidden) {
		return "", broken("The note contains characters that can't be shown.")
	}
	if utf8.RuneCountInString(note) > InviteNoteMax {
		return "", broken("Use at most 80 characters for the note.")
	}
	return note, nil
}

// InviteState is what decides whether an invite works.
type InviteState struct {
	MaxUses   *int
	Uses      int
	ExpiresAt *time.Time
}

// Works reports whether someone can still join with the invite at now.
func (s InviteState) Works(now time.Time) bool {
	return (s.MaxUses == nil || s.Uses < *s.MaxUses) && (s.ExpiresAt == nil || now.Before(*s.ExpiresAt))
}
