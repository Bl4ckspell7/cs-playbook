package domain

import (
	"strings"
	"testing"
)

func TestCleanServer(t *testing.T) {
	for in, want := range map[string]string{
		"":                          "",
		"\t203.0.113.10:27015\n":    "203.0.113.10:27015", //nolint:gocritic // the spaces are the point
		"203.0.113.10":              "203.0.113.10",
		"cs.example.org:27015":      "cs.example.org:27015",
		"My-Server.example.org":     "My-Server.example.org",
		"localhost:1":               "localhost:1",
		"2001:db8::1":               "[2001:db8::1]",
		"[2001:DB8:0::1]":           "[2001:db8::1]",
		"[2001:db8::1]:27015":       "[2001:db8::1]:27015",
		"xn--bcher-kva.example:443": "xn--bcher-kva.example:443",
	} {
		if got, err := CleanServer(in); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"203.0.113.10:27015; quit", "203.0.113.10;quit", "a.example\";quit", "a.example quit", "a.example\nquit",
		"a.example:27015 +exec x", "a.example:", "a.example:0", "a.example:65536", "a.example:+27", "a.example:027",
		":27015", "http://a.example", "a.example/x", "-a.example", "a..example", "bücher.example", "[a.example]",
		"[2001:db8::1", "[2001:db8::1]x", "[2001:db8::1%eth0]:1", "fe80::1%eth0", "[]:1", "a:b:c",
		strings.Repeat("a.", 130) + "de",
	} {
		if got, err := CleanServer(in); err == nil {
			t.Errorf("%q was accepted as %q", in, got)
		}
	}
}

func TestCheckServerPassword(t *testing.T) {
	for _, ok := range []string{"", "x", "sample-pass", `!#$%&()*+,-./:<=>?@[\]^_{|}~`, strings.Repeat("p", 64)} {
		if err := CheckServerPassword(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{
		"a;quit", "a b", " a", `a"b`, "a'b", "a`b", "a\nb", "a\tb", "pässwort", "a\x00", strings.Repeat("p", 65),
	} {
		if err := CheckServerPassword(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestCleanVoice(t *testing.T) {
	long := strings.Repeat("ä", 500)
	for in, want := range map[string]string{
		"  ": "", " TeamSpeak\r\nts.example.com ": "TeamSpeak\nts.example.com", long: long,
	} {
		if got, err := CleanVoice(in); err != nil || got != want {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{long + "x", "a\x00b", "a\u202eb"} {
		if _, err := CleanVoice(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
