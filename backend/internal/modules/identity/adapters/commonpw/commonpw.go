// Package commonpw knows the passwords people pick most, so sign-up can refuse them. The embedded list
// is Pwdb-Public's top 1M (MIT, via SecLists, MIT), cut to the entries long enough for the length
// rule; `make common-passwords` regenerates it.
package commonpw

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"io"
	"slices"
	"strings"
)

//go:embed passwords.txt.gz
var data []byte

// List holds the common passwords: NFKC-normalised, lower-cased and sorted.
type List struct{ words []string }

// Load reads the embedded list.
func Load() (*List, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	words := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if !slices.IsSorted(words) {
		return nil, errors.New("commonpw: the list is not sorted; regenerate it")
	}
	return &List{words: words}, nil
}

// Contains reports whether password, NFKC-normalised already, is on the list, ignoring case.
func (l *List) Contains(password string) bool {
	_, found := slices.BinarySearch(l.words, strings.ToLower(password))
	return found
}

// Len returns how many passwords the list holds.
func (l *List) Len() int { return len(l.words) }
