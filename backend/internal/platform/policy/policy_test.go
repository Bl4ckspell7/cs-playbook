package policy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

// The permissions as the design lists them: owner, admin, editor, viewer, room guest, nobody.
var want = map[Action][6]bool{
	View:        {true, true, true, true, false, false},
	Edit:        {true, true, true, false, false, false},
	Transfer:    {true, true, true, false, false, false},
	EditMaps:    {true, true, true, false, false, false},
	HostRooms:   {true, true, true, false, false, false},
	ReadDetails: {true, true, true, true, false, false},
	Manage:      {true, true, false, false, false, false},
	Own:         {true, false, false, false, false, false},
}

var roles = [6]Role{Owner, Admin, Editor, Viewer, RoomGuest, Nobody}

func TestCan(t *testing.T) {
	for action, row := range want {
		for i, role := range roles {
			if got := Can(role, action); got != row[i] {
				t.Errorf("Can(%q, %q) = %v, want %v", role, action, got, row[i])
			}
		}
	}
	if Can(Owner, "no-such-action") || Can("no-such-role", View) {
		t.Error("something unknown is allowed")
	}
}

// Who may change whom: the owner everyone but themselves, admins only editors and viewers. Whatever
// isn't listed is refused.
func TestCanSetRoleAndRemove(t *testing.T) {
	below := map[Role][]Role{Owner: {Admin, Editor, Viewer}, Admin: {Editor, Viewer}}
	for _, by := range roles {
		for _, from := range roles {
			may := slices.Contains(below[by], from)
			if got := CanRemove(by, from); got != may {
				t.Errorf("CanRemove(%q, %q) = %v, want %v", by, from, got, may)
			}
			for _, to := range roles {
				want := may && slices.Contains(below[by], to)
				if got := CanSetRole(by, from, to); got != want {
					t.Errorf("CanSetRole(%q, %q, %q) = %v, want %v", by, from, to, got, want)
				}
			}
		}
	}
}

// Every role and action the package declares has its place in the table above, so a new one can't go
// in without a decision for each of them.
func TestTheTableIsComplete(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "policy.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]int{}
	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			if typ, ok := spec.(*ast.ValueSpec).Type.(*ast.Ident); ok {
				declared[typ.Name]++
			}
		}
	}
	if declared["Action"] != len(want) || len(allowed) != len(want) {
		t.Errorf("%d actions declared, %d allowed, %d in the test's table", declared["Action"], len(allowed), len(want))
	}
	if declared["Role"] != len(roles) {
		t.Errorf("%d roles declared, %d in the test's table", declared["Role"], len(roles))
	}
}
