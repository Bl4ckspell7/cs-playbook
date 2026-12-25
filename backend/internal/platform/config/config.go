// Package config reads the process configuration from CSP_* environment variables.
//
// Every secret can also come from a file named by the same variable with a _FILE suffix, so container
// secrets never have to sit in the environment. Unknown CSP_* variables are an error: a typo must not
// silently fall back to a default.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
)

// Config is the validated configuration shared by every command that touches the database.
type Config struct {
	DatabaseURL Secret
	HTTPAddr    string
	LogLevel    slog.Level
	LogFormat   string
	// PublicURL is where users open the app. Only the commands that need it require it.
	PublicURL Origin
	// TrustedProxies are the reverse proxies whose X-Forwarded-For says who the client is.
	TrustedProxies []netip.Prefix
	// SteamAPIKey lets Steam sign-up suggest the Steam name; Steam sign-in works without it.
	SteamAPIKey Secret
	// DiscordClientID and DiscordClientSecret are those of the instance's Discord application; both
	// are empty when it has none, and then Discord sign-in is off.
	DiscordClientID     string
	DiscordClientSecret Secret
	// FieldKey encrypts single fields in the database, such as a team's server password: one or more
	// keys as seal.New reads them. Only serve requires it.
	FieldKey Secret
	// DevFakeProviders points Steam and Discord sign-in at the fakes of development builds.
	DevFakeProviders bool
}

const (
	prefix     = "CSP_"
	fileSuffix = "_FILE"

	envDatabaseURL = "CSP_DATABASE_URL"
	envHTTPAddr    = "CSP_HTTP_ADDR"
	envLogLevel    = "CSP_LOG_LEVEL"
	envLogFormat   = "CSP_LOG_FORMAT"
	envPublicURL   = "CSP_PUBLIC_URL"
	envProxies     = "CSP_TRUSTED_PROXIES"
	envSteamKey    = "CSP_STEAM_API_KEY"
	envDiscordID   = "CSP_DISCORD_CLIENT_ID"
	envDiscordKey  = "CSP_DISCORD_CLIENT_SECRET"
	envFieldKey    = "CSP_FIELD_KEY"
	envFakes       = "CSP_DEV_FAKE_PROVIDERS"
)

// The accepted values of CSP_LOG_FORMAT.
const (
	FormatJSON = "json"
	FormatText = "text"
)

var (
	plainVars  = []string{envHTTPAddr, envLogLevel, envLogFormat, envPublicURL, envProxies, envDiscordID, envFakes}
	secretVars = []string{envDatabaseURL, envSteamKey, envDiscordKey, envFieldKey}
)

// Load reads the configuration from environ, in the KEY=value form of os.Environ.
func Load(environ []string) (Config, error) {
	env := map[string]string{}
	for _, kv := range environ {
		key, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, prefix) {
			env[key] = value
		}
	}

	var errs []error
	for key := range env {
		if !known(key) {
			errs = append(errs, fmt.Errorf("unknown variable %s", key))
		}
	}

	dbURL, err := secret(env, envDatabaseURL)
	if err != nil {
		errs = append(errs, err)
	} else if dbURL.Empty() {
		errs = append(errs, fmt.Errorf("%s (or %s%s) is required", envDatabaseURL, envDatabaseURL, fileSuffix))
	}

	cfg := Config{
		DatabaseURL: dbURL,
		HTTPAddr:    valueOr(env, envHTTPAddr, ":8080"),
		LogFormat:   valueOr(env, envLogFormat, FormatJSON),
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(valueOr(env, envLogLevel, "info"))); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", envLogLevel, err))
	}
	if cfg.LogFormat != FormatJSON && cfg.LogFormat != FormatText {
		errs = append(errs, fmt.Errorf("%s must be %q or %q, not %q", envLogFormat, FormatJSON, FormatText, cfg.LogFormat))
	}
	if raw := env[envPublicURL]; raw != "" {
		if cfg.PublicURL, err = parseOrigin(raw); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", envPublicURL, err))
		}
	}
	if cfg.TrustedProxies, err = parsePrefixes(env[envProxies]); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", envProxies, err))
	}
	if cfg.SteamAPIKey, err = secret(env, envSteamKey); err != nil {
		errs = append(errs, err)
	}
	if cfg.FieldKey, err = secret(env, envFieldKey); err != nil {
		errs = append(errs, err)
	}
	if cfg.DiscordClientID, cfg.DiscordClientSecret, err = discordApp(env); err != nil {
		errs = append(errs, err)
	}
	if raw := env[envFakes]; raw != "" {
		if cfg.DevFakeProviders, err = strconv.ParseBool(raw); err != nil {
			errs = append(errs, fmt.Errorf("%s must be true or false, not %q", envFakes, raw))
		}
	}

	slices.SortFunc(errs, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	return cfg, errors.Join(errs...)
}

// RequirePublicURL fails when CSP_PUBLIC_URL is not set, for the commands that build links or cookies.
func (c Config) RequirePublicURL() error {
	if c.PublicURL.Empty() {
		return fmt.Errorf("%s is required: the address people open the app at, such as https://cs.example.org", envPublicURL)
	}
	return nil
}

// FieldBox returns the box that encrypts single fields. It fails when CSP_FIELD_KEY is missing or
// isn't a key, and says how to make one.
func (c Config) FieldBox() (*seal.Box, error) {
	const howTo = "make one with: openssl rand -base64 32"
	if c.FieldKey.Empty() {
		return nil, fmt.Errorf("%s (or %s%s) is required, to encrypt server and voice details; %s", envFieldKey, envFieldKey, fileSuffix, howTo)
	}
	box, err := seal.New(c.FieldKey.Reveal())
	if err != nil {
		return nil, fmt.Errorf("%s: %w; %s", envFieldKey, err, howTo)
	}
	return box, nil
}

// Origin is a scheme and host, such as https://cs.example.org: the app is served from the root.
type Origin struct {
	Scheme string
	Host   string // with the port, if any
}

// Empty reports whether no origin is set.
func (o Origin) Empty() bool { return o.Host == "" }

// Secure reports whether the origin is served over HTTPS.
func (o Origin) Secure() bool { return o.Scheme == "https" }

// String renders the origin without a trailing slash.
func (o Origin) String() string { return o.Scheme + "://" + o.Host }

// Link returns the absolute URL of path, which starts with a slash.
func (o Origin) Link(path string) string { return o.String() + path }

func parseOrigin(raw string) (Origin, error) {
	u, err := url.Parse(raw)
	switch {
	case err != nil:
		return Origin{}, errors.New("not a URL")
	case u.Scheme != "http" && u.Scheme != "https":
		return Origin{}, fmt.Errorf("must start with https:// or http://, not %q", raw)
	case u.Host == "" || u.User != nil || u.Opaque != "":
		return Origin{}, fmt.Errorf("must be a scheme and a host, such as https://cs.example.org, not %q", raw)
	case (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery:
		return Origin{}, fmt.Errorf("must have no path, query or fragment: the app is served from the root, not %q", raw)
	}
	return Origin{Scheme: u.Scheme, Host: strings.ToLower(u.Host)}, nil
}

// parsePrefixes reads a comma-separated list of networks (10.89.0.0/24) and addresses (10.89.0.2).
func parsePrefixes(raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for part := range strings.SplitSeq(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if p, err := netip.ParsePrefix(part); err == nil {
			out = append(out, p.Masked())
			continue
		}
		ip, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("%q is neither an address nor a network such as 10.89.0.0/24", part)
		}
		ip = ip.Unmap()
		out = append(out, netip.PrefixFrom(ip, ip.BitLen()))
	}
	return out, nil
}

// discordApp reads the credentials of the instance's Discord application: both or neither.
func discordApp(env map[string]string) (id string, clientSecret Secret, err error) {
	id = env[envDiscordID]
	if clientSecret, err = secret(env, envDiscordKey); err != nil {
		return "", Secret{}, err
	}
	if (id == "") != clientSecret.Empty() {
		return "", Secret{}, fmt.Errorf("set both %s and %s (or %s%s), or neither", envDiscordID, envDiscordKey, envDiscordKey, fileSuffix)
	}
	// The ID is public: it is in every sign-in's URL. If someone swaps the two, the secret must not end
	// up there, nor in this error.
	if strings.Trim(id, "0123456789") != "" {
		return "", Secret{}, fmt.Errorf("%s must be the application's ID, which has only digits", envDiscordID)
	}
	return id, clientSecret, nil
}

func known(key string) bool {
	return slices.Contains(plainVars, key) || slices.Contains(secretVars, key) ||
		slices.Contains(secretVars, strings.TrimSuffix(key, fileSuffix))
}

func valueOr(env map[string]string, key, fallback string) string {
	if v := env[key]; v != "" {
		return v
	}
	return fallback
}

// secret reads key from the environment or from the file that key_FILE names, never both.
func secret(env map[string]string, key string) (Secret, error) {
	inline, path := env[key], env[key+fileSuffix]
	switch {
	case inline != "" && path != "":
		return Secret{}, fmt.Errorf("set %s or %s%s, not both", key, key, fileSuffix)
	case path != "":
		data, err := os.ReadFile(path) //nolint:gosec // the operator names the file on purpose
		if err != nil {
			return Secret{}, fmt.Errorf("%s%s: %w", key, fileSuffix, err)
		}
		// Secret files usually end with a newline that is not part of the value.
		return NewSecret(strings.TrimRight(string(data), "\r\n")), nil
	default:
		return NewSecret(inline), nil
	}
}
