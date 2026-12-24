package domain

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// The limits of a roster.
const (
	// Places is how many players a roster has. They are numbered from 1.
	Places        = 5
	PlayerNameMax = 32
	GameRolesMax  = 3
	GameRoleMax   = 20
)

// Colours are the colours the game gives teammates, by the number of the place that starts with it.
var Colours = [Places]string{"blue", "green", "yellow", "orange", "purple"}

// GameRoles are the in-game roles the app suggests, as they are written. A place can have others.
var GameRoles = []string{"IGL", "Entry", "AWP", "Support", "Lurker", "Anchor"}

// CheckColour reports whether colour is one of Colours.
func CheckColour(colour string) error {
	if !slices.Contains(Colours[:], colour) {
		return broken("Use blue, green, yellow, orange or purple.")
	}
	return nil
}

// CleanPlayerName trims the name of a player without an account and reports why it can't be one.
func CleanPlayerName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.ContainsFunc(name, hidden) {
		return "", broken("The name contains characters that can't be shown.")
	}
	if n := utf8.RuneCountInString(name); n < 1 || n > PlayerNameMax {
		return "", broken("Use 1 to 32 characters for the player's name.")
	}
	return name, nil
}

// CleanGameRoles trims a place's in-game roles and reports why they can't be that. The suggested ones
// get their usual spelling, and one named twice stays once.
func CleanGameRoles(roles []string) ([]string, error) {
	out := make([]string, 0, len(roles))
	for _, role := range roles {
		role = strings.TrimSpace(role)
		if n := utf8.RuneCountInString(role); n < 1 || n > GameRoleMax || strings.ContainsFunc(role, hidden) {
			return nil, broken("Use 1 to 20 characters for an in-game role.")
		}
		same := func(other string) bool { return strings.EqualFold(role, other) }
		if i := slices.IndexFunc(GameRoles, same); i >= 0 {
			role = GameRoles[i]
		}
		if !slices.ContainsFunc(out, same) {
			out = append(out, role)
		}
	}
	if len(out) > GameRolesMax {
		return nil, broken("Use at most 3 in-game roles.")
	}
	return out, nil
}
