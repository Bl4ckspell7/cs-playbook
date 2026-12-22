// Package policy holds the permissions in a space: which role may do what. Every module's use cases
// ask Can, so the web app, the API and later clients follow the same rules.
package policy

import "slices"

// Role is what someone is in a space. The zero Role is nobody: a visitor, or an account that isn't a
// member.
type Role string

// The roles. A personal space has only its owner.
const (
	Nobody Role = ""
	Owner  Role = "owner"
	Admin  Role = "admin"
	Editor Role = "editor"
	Viewer Role = "viewer"
	// RoomGuest came through a room's guest link and sees that room only, so no action in the rest of
	// the space is theirs.
	RoomGuest Role = "room-guest"
)

// Action is something done in a space.
type Action string

// The actions.
const (
	// View reads what only members see: content, and that a private team exists.
	View Action = "view"
	// Edit creates, changes and deletes content.
	Edit Action = "edit"
	// Transfer copies content out and moves it in, exports it, publishes it and shares links to it. A
	// viewer can't take the playbook along.
	Transfer Action = "transfer"
	// EditMaps changes callouts, map roles and tables.
	EditMaps Action = "edit-maps"
	// HostRooms opens and saves rooms.
	HostRooms Action = "host-rooms"
	// ReadDetails reads the server and voice details.
	ReadDetails Action = "read-details"
	// Manage changes the settings, the invites and the members; which members, CanSetRole and
	// CanRemove say.
	Manage Action = "manage"
	// Own hands the team over or deletes it.
	Own Action = "own"
)

var (
	everyone = []Role{Owner, Admin, Editor, Viewer}
	editors  = []Role{Owner, Admin, Editor}
	admins   = []Role{Owner, Admin}
	owner    = []Role{Owner}
)

var allowed = map[Action][]Role{
	View:        everyone,
	Edit:        editors,
	Transfer:    editors,
	EditMaps:    editors,
	HostRooms:   editors,
	ReadDetails: everyone,
	Manage:      admins,
	Own:         owner,
}

// Can reports whether role may do action. Anything it doesn't know is refused.
func Can(role Role, action Action) bool {
	return slices.Contains(allowed[action], role)
}

// CanGrant reports whether by may give someone role, and so take it away again. Only the owner makes
// admins. Nobody grants the ownership: it is handed over.
func CanGrant(by, role Role) bool {
	switch role {
	case Editor, Viewer:
		return Can(by, Manage)
	case Admin:
		return Can(by, Own)
	default:
		return false
	}
}

// CanSetRole reports whether by may change a member's role from from to to.
func CanSetRole(by, from, to Role) bool { return CanGrant(by, from) && CanGrant(by, to) }

// CanRemove reports whether by may remove a member with this role. Leaving is another matter: anyone
// but the owner may.
func CanRemove(by, member Role) bool { return CanGrant(by, member) }
