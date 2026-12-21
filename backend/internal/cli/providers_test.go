package cli

import (
	"slices"
	"testing"
)

// The dev sign-in lets anyone sign in as anyone: a build without the devlogin tag, as every release
// is, must not offer it.
func TestDevSignInOnlyWithItsTag(t *testing.T) {
	var names []string
	for _, p := range loginProviders() {
		names = append(names, p.Name())
	}
	if got := slices.Contains(names, "dev"); got != devLoginTag {
		t.Errorf("providers %v; dev sign-in %v, want %v", names, got, devLoginTag)
	}
}
