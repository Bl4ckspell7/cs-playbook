package domain

import (
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The limits of a team's server and voice details.
const (
	ServerPasswordMax = 64
	VoiceMax          = 500
	hostMax           = 253
)

var hostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*$`)

// CleanServer trims the address of a game server, a host with or without a port, and reports why it
// can't be one. A team can do without.
//
// Members paste it into their game's console, as `connect <address>; password <password>`: whoever
// edits the details must not get to run anything else there. So only what a host and a port need passes.
func CleanServer(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", nil
	}
	bad := broken("Use the server's address, such as 203.0.113.10:27015 or cs.example.org:27015.")
	if ip, err := netip.ParseAddr(address); err == nil && ip.Is6() && ip.Zone() == "" {
		return "[" + ip.String() + "]", nil // without the brackets, its end would read as a port
	}
	host, port := address, ""
	if h, p, err := net.SplitHostPort(address); err == nil {
		host, port = h, p
		if n, err := strconv.ParseUint(p, 10, 16); err != nil || n == 0 || strconv.FormatUint(n, 10) != p {
			return "", bad
		}
	} else if inner, ok := strings.CutPrefix(address, "["); ok {
		if inner, ok = strings.CutSuffix(inner, "]"); !ok || !strings.Contains(inner, ":") {
			return "", bad
		}
		host = inner
	}
	if strings.Contains(host, ":") {
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return "", bad
		}
		host = "[" + ip.String() + "]"
	} else if len(host) > hostMax || !hostPattern.MatchString(host) {
		return "", bad
	}
	if port != "" {
		host += ":" + port
	}
	return host, nil
}

// CheckServerPassword reports why password can't be a game server's. A server can do without. No
// spaces, quotes or semicolons, which would end it in the console; see CleanServer.
func CheckServerPassword(password string) error {
	if len(password) > ServerPasswordMax {
		return broken("Use at most 64 characters for the server's password.")
	}
	for _, r := range password {
		if r <= ' ' || r > '~' || strings.ContainsRune("\"'`;", r) {
			return broken("The server's password can't have spaces, quotes, semicolons or letters beyond a–z.")
		}
	}
	return nil
}

// CleanVoice trims the text about the voice server and reports why it can't be one. It is plain text;
// line breaks stay.
func CleanVoice(voice string) (string, error) {
	voice = strings.TrimSpace(strings.ReplaceAll(voice, "\r\n", "\n"))
	if strings.ContainsFunc(voice, func(r rune) bool { return r != '\n' && hidden(r) }) {
		return "", broken("The voice details contain characters that can't be shown.")
	}
	if utf8.RuneCountInString(voice) > VoiceMax {
		return "", broken("Use at most 500 characters for the voice details.")
	}
	return voice, nil
}
