// Command gen writes passwords.txt.gz, the common-password list, from a pinned download: Pwdb-Public's
// top 1M (MIT) as SecLists (MIT) ships it. It keeps the entries sign-up's length rule would let
// through, NFKC-normalised and lower-cased, sorted and without duplicates.
//
//	make common-passwords
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	source       = "https://raw.githubusercontent.com/danielmiessler/SecLists/12274c98fdebe98c7a7284914436a472ed469aed/Passwords/Common-Credentials/Pwdb_top-1000000.txt"
	sourceSHA256 = "e9a88f67aafe65496682dc374559ee714e978bee50314767494c3e37a18c9fc8"
	// minLength is the shortest password sign-up accepts (domain.PasswordMin): shorter entries fail
	// that rule anyway.
	minLength = 12
)

func main() {
	out := flag.String("out", "backend/internal/modules/identity/adapters/commonpw/passwords.txt.gz", "the file to write")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	body, err := download(ctx)
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(body); hex.EncodeToString(sum[:]) != sourceSHA256 {
		return fmt.Errorf("the download's SHA-256 is %x, not the pinned %s", sum, sourceSHA256)
	}

	set := map[string]struct{}{}
	for line := range strings.Lines(string(body)) {
		line = strings.TrimRight(line, "\r\n")
		if !utf8.ValidString(line) {
			continue
		}
		if w := strings.ToLower(norm.NFKC.String(line)); utf8.RuneCountInString(w) >= minLength {
			set[w] = struct{}{}
		}
	}
	words := slices.Sorted(maps.Keys(set))

	// No name or time in the gzip header, so the same input always gives the same file.
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	for _, w := range words {
		if _, err := io.WriteString(zw, w+"\n"); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil { //nolint:gosec // a source file, read by the build
		return err
	}
	fmt.Printf("%s: %d passwords, %d bytes\n", out, len(words), buf.Len())
	return nil
}

func download(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("download: " + resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}
