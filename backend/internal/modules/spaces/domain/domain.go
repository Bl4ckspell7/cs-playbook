// Package domain holds the spaces module's rules: what makes a team's name, tag, address, links and
// Discord invite. It imports the standard library only.
package domain

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The limits. The database checks them too.
const (
	NameMin  = 2
	NameMax  = 40
	TagMin   = 2
	TagMax   = 5
	SlugMin  = 3
	SlugMax  = 32
	AboutMax = 1000
	LinksMax = 10
	LabelMax = 40
	URLMax   = 500

	// OwnedTeamsMax is how many teams an account can own.
	OwnedTeamsMax = 10
	// OldSlugsMax is how many of its earlier addresses a team keeps.
	OldSlugsMax = 3
)

// CodeSlugReserved is the code of an address nobody can take.
const CodeSlugReserved = "slug-reserved"

// RuleError says which rule an input breaks, in words for the user. Code names the rule for clients
// that word the message themselves; only some rules have one.
type RuleError struct {
	Code    string
	Message string
}

func (e *RuleError) Error() string { return e.Message }

func broken(message string) error { return &RuleError{Message: message} }

// hidden reports characters a text must not carry: control characters and the bidirectional overrides
// and isolates, which can make a name read as another.
func hidden(r rune) bool {
	return unicode.IsControl(r) || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069
}

// CleanName trims a team's name and reports why it can't be one.
func CleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.ContainsFunc(name, hidden) {
		return "", broken("The name contains characters that can't be shown.")
	}
	if n := utf8.RuneCountInString(name); n < NameMin || n > NameMax {
		return "", broken("Use 2 to 40 characters for the name.")
	}
	return name, nil
}

var tagPattern = regexp.MustCompile(`^[A-Z0-9]*$`)

// CleanTag puts a team's tag in capitals and reports why it can't be one. A team can do without.
func CleanTag(tag string) (string, error) {
	tag = strings.ToUpper(strings.TrimSpace(tag))
	if !tagPattern.MatchString(tag) || tag != "" && (len(tag) < TagMin || len(tag) > TagMax) {
		return "", broken("Use 2 to 5 letters a–z and digits for the tag, or none.")
	}
	return tag, nil
}

// reserved are addresses that could pass for the instance or its staff.
var reserved = []string{
	"admin", "administrator", "cs-playbook", "csplaybook", "deleted", "moderator", "official", "root",
	"staff", "support", "system",
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CheckSlug reports why slug can't be a team's address, or nil.
func CheckSlug(slug string) error {
	switch {
	case len(slug) < SlugMin || len(slug) > SlugMax:
		return broken("Use 3 to 32 characters for the address.")
	case !slugPattern.MatchString(slug):
		return broken("Use only letters a–z, digits and single hyphens between them for the address.")
	case slices.Contains(reserved, slug):
		return &RuleError{Code: CodeSlugReserved, Message: "This address is reserved."}
	}
	return nil
}

// CleanAbout trims a team's description and reports why it can't be one. It is plain text; line breaks
// stay.
func CleanAbout(about string) (string, error) {
	about = strings.TrimSpace(strings.ReplaceAll(about, "\r\n", "\n"))
	if strings.ContainsFunc(about, func(r rune) bool { return r != '\n' && hidden(r) }) {
		return "", broken("The description contains characters that can't be shown.")
	}
	if utf8.RuneCountInString(about) > AboutMax {
		return "", broken("Use at most 1000 characters for the description.")
	}
	return about, nil
}

// Link is a link on a team's page.
type Link struct {
	Label string
	URL   string
}

// CleanLinks trims the links and reports why they can't be on a team's page.
func CleanLinks(links []Link) ([]Link, error) {
	if len(links) > LinksMax {
		return nil, broken("Use at most 10 links.")
	}
	out := make([]Link, 0, len(links))
	for _, l := range links {
		label := strings.TrimSpace(l.Label)
		if n := utf8.RuneCountInString(label); n < 1 || n > LabelMax || strings.ContainsFunc(label, hidden) {
			return nil, broken("Give each link a name of 1 to 40 characters.")
		}
		u, err := cleanURL(l.URL)
		if err != nil {
			return nil, err
		}
		out = append(out, Link{Label: label, URL: u})
	}
	return out, nil
}

// cleanURL accepts web addresses only: any other scheme, such as javascript:, could run code, and a
// user name in front of the host could make it read as another.
func cleanURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Hostname() == "" || u.User != nil {
		return "", broken("A link has to be a web address that starts with https:// or http://.")
	}
	s := u.String()
	if len(s) > URLMax {
		return "", broken("Use at most 500 characters for a link's address.")
	}
	return s, nil
}

var discordInvite = regexp.MustCompile(
	`^(?:https?://)?(?:www\.)?(?:discord\.gg|(?:discord|discordapp)\.com/invite)/([A-Za-z0-9-]{2,32})/?(?:\?.*)?$`)

// CleanDiscordInvite brings an invite link to its short form, https://discord.gg/<code>, and reports
// why it isn't one. A team can do without.
func CleanDiscordInvite(invite string) (string, error) {
	invite = strings.TrimSpace(invite)
	if invite == "" {
		return "", nil
	}
	m := discordInvite.FindStringSubmatch(invite)
	if m == nil {
		return "", broken("Use a Discord invite link, such as https://discord.gg/abc123.")
	}
	return "https://discord.gg/" + m[1], nil
}
