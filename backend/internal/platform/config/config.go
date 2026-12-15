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
	"os"
	"slices"
	"strings"
)

// Config is the validated configuration shared by every command that touches the database.
type Config struct {
	DatabaseURL Secret
	HTTPAddr    string
	LogLevel    slog.Level
	LogFormat   string
}

const (
	prefix     = "CSP_"
	fileSuffix = "_FILE"

	envDatabaseURL = "CSP_DATABASE_URL"
	envHTTPAddr    = "CSP_HTTP_ADDR"
	envLogLevel    = "CSP_LOG_LEVEL"
	envLogFormat   = "CSP_LOG_FORMAT"
)

// The accepted values of CSP_LOG_FORMAT.
const (
	FormatJSON = "json"
	FormatText = "text"
)

var (
	plainVars  = []string{envHTTPAddr, envLogLevel, envLogFormat}
	secretVars = []string{envDatabaseURL}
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

	slices.SortFunc(errs, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	return cfg, errors.Join(errs...)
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
