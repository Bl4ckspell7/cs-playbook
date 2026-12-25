package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	urlFile := filepath.Join(dir, "db-url")
	if err := os.WriteFile(urlFile, []byte("postgres://from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "steam-key")
	if err := os.WriteFile(keyFile, []byte("KEY-FROM-FILE\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// want leaves the secrets empty; wantURL, wantKey and wantSecret are compared through Reveal.
	tests := []struct {
		name       string
		env        []string
		wantURL    string
		wantKey    string
		wantSecret string
		want       Config
		wantErr    string
	}{
		{
			name:    "defaults",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "PATH=/bin", "OTHER_DATABASE_URL=ignored"},
			wantURL: "postgres://x",
			want:    Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON},
		},
		{
			name: "everything set",
			env: []string{"CSP_DATABASE_URL=postgres://x", "CSP_HTTP_ADDR=127.0.0.1:9000",
				"CSP_LOG_LEVEL=debug", "CSP_LOG_FORMAT=text"},
			wantURL: "postgres://x",
			want:    Config{HTTPAddr: "127.0.0.1:9000", LogLevel: slog.LevelDebug, LogFormat: FormatText},
		},
		{
			name:    "secret from file without its trailing newline",
			env:     []string{"CSP_DATABASE_URL_FILE=" + urlFile},
			wantURL: "postgres://from-file",
			want:    Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON},
		},
		{name: "database URL missing", env: nil, wantErr: "CSP_DATABASE_URL (or CSP_DATABASE_URL_FILE) is required"},
		{
			name:    "inline and file both set",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_DATABASE_URL_FILE=" + urlFile},
			wantErr: "set CSP_DATABASE_URL or CSP_DATABASE_URL_FILE, not both",
		},
		{
			name:    "missing secret file",
			env:     []string{"CSP_DATABASE_URL_FILE=" + filepath.Join(dir, "nope")},
			wantErr: "CSP_DATABASE_URL_FILE: open",
		},
		{
			name:    "typo in a variable name",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_HTTP_ADRR=:1"},
			wantErr: "unknown variable CSP_HTTP_ADRR",
		},
		{
			name:    "_FILE only exists for secrets",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_HTTP_ADDR_FILE=/x"},
			wantErr: "unknown variable CSP_HTTP_ADDR_FILE",
		},
		{
			name:    "public URL, host lowercased and the root slash dropped",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_PUBLIC_URL=https://CS.Example.org:8443/"},
			wantURL: "postgres://x",
			want: Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON,
				PublicURL: Origin{Scheme: "https", Host: "cs.example.org:8443"}},
		},
		{
			name: "trusted proxies, networks masked and addresses as single hosts",
			env: []string{"CSP_DATABASE_URL=postgres://x",
				"CSP_TRUSTED_PROXIES= 10.89.0.7/24, 10.89.1.2 ,fd00::/8,::ffff:192.0.2.1,"},
			wantURL: "postgres://x",
			want: Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON,
				TrustedProxies: []netip.Prefix{
					netip.MustParsePrefix("10.89.0.0/24"), netip.MustParsePrefix("10.89.1.2/32"),
					netip.MustParsePrefix("fd00::/8"), netip.MustParsePrefix("192.0.2.1/32"),
				}},
		},
		{
			name:    "trusted proxy that is no address",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_TRUSTED_PROXIES=10.89.0.0/24,caddy"},
			wantErr: `CSP_TRUSTED_PROXIES: "caddy" is neither an address nor a network`,
		},
		{
			name:    "public URL with a path",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_PUBLIC_URL=https://example.org/cs"},
			wantErr: "CSP_PUBLIC_URL: must have no path, query or fragment",
		},
		{
			name:    "public URL without a scheme",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_PUBLIC_URL=cs.example.org"},
			wantErr: "CSP_PUBLIC_URL: must start with https:// or http://",
		},
		{
			name:    "public URL with credentials",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_PUBLIC_URL=https://a:b@cs.example.org"},
			wantErr: "CSP_PUBLIC_URL: must be a scheme and a host",
		},
		{
			name:    "Steam key from a file, and the fake providers",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_STEAM_API_KEY_FILE=" + keyFile, "CSP_DEV_FAKE_PROVIDERS=true"},
			wantURL: "postgres://x",
			wantKey: "KEY-FROM-FILE",
			want:    Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON, DevFakeProviders: true},
		},
		{
			name:    "Steam key inline",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_STEAM_API_KEY=INLINE", "CSP_DEV_FAKE_PROVIDERS=false"},
			wantURL: "postgres://x",
			wantKey: "INLINE",
			want:    Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON},
		},
		{
			name:    "fake providers neither true nor false",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_DEV_FAKE_PROVIDERS=yes"},
			wantErr: `CSP_DEV_FAKE_PROVIDERS must be true or false, not "yes"`,
		},
		{
			name: "a Discord application",
			env: []string{"CSP_DATABASE_URL=postgres://x", "CSP_DISCORD_CLIENT_ID=157730590492196864",
				"CSP_DISCORD_CLIENT_SECRET_FILE=" + keyFile},
			wantURL:    "postgres://x",
			wantSecret: "KEY-FROM-FILE",
			want: Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, LogFormat: FormatJSON,
				DiscordClientID: "157730590492196864"},
		},
		{
			name:    "a Discord ID without its secret",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_DISCORD_CLIENT_ID=157730590492196864"},
			wantErr: "set both CSP_DISCORD_CLIENT_ID and CSP_DISCORD_CLIENT_SECRET (or CSP_DISCORD_CLIENT_SECRET_FILE), or neither",
		},
		{
			name:    "a Discord secret without its ID",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_DISCORD_CLIENT_SECRET=s"},
			wantErr: "set both CSP_DISCORD_CLIENT_ID and CSP_DISCORD_CLIENT_SECRET",
		},
		{
			name:    "bad log level and format",
			env:     []string{"CSP_DATABASE_URL=postgres://x", "CSP_LOG_LEVEL=loud", "CSP_LOG_FORMAT=xml"},
			wantErr: `CSP_LOG_FORMAT must be "json" or "text", not "xml"` + "\n" + "CSP_LOG_LEVEL: ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(tt.env)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.DatabaseURL.Reveal() != tt.wantURL {
				t.Errorf("database URL %q, want %q", got.DatabaseURL.Reveal(), tt.wantURL)
			}
			if got.SteamAPIKey.Reveal() != tt.wantKey {
				t.Errorf("Steam key %q, want %q", got.SteamAPIKey.Reveal(), tt.wantKey)
			}
			if got.DiscordClientSecret.Reveal() != tt.wantSecret {
				t.Errorf("Discord secret %q, want %q", got.DiscordClientSecret.Reveal(), tt.wantSecret)
			}
			got.DatabaseURL, got.SteamAPIKey, got.DiscordClientSecret = Secret{}, Secret{}, Secret{}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

// The client ID is public, so a swapped pair would publish the secret at the first sign-in.
func TestSwappedDiscordCredentialsStayPrivate(t *testing.T) {
	const secret = "aB3-the-secret_9"
	_, err := Load([]string{"CSP_DATABASE_URL=postgres://x", "CSP_DISCORD_CLIENT_ID=" + secret,
		"CSP_DISCORD_CLIENT_SECRET=157730590492196864"})
	if err == nil || !strings.Contains(err.Error(), "CSP_DISCORD_CLIENT_ID must be the application's ID") {
		t.Fatalf("error %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("the error shows the secret: %v", err)
	}
}

func TestOrigin(t *testing.T) {
	var unset Config
	if err := unset.RequirePublicURL(); err == nil || !strings.Contains(err.Error(), "CSP_PUBLIC_URL is required") {
		t.Errorf("RequirePublicURL without one: %v", err)
	}
	cfg, err := Load([]string{"CSP_DATABASE_URL=postgres://x", "CSP_PUBLIC_URL=http://localhost:5173"})
	if err != nil || cfg.RequirePublicURL() != nil {
		t.Fatalf("Load: %v", err)
	}
	o := cfg.PublicURL
	if o.Secure() || o.String() != "http://localhost:5173" || o.Link("/join/x") != "http://localhost:5173/join/x" {
		t.Errorf("origin %#v: Secure %v, String %q", o, o.Secure(), o.String())
	}
	if !(Origin{Scheme: "https", Host: "a"}).Secure() {
		t.Error("an https origin is not secure")
	}
}

func TestFieldBox(t *testing.T) {
	load := func(env ...string) Config {
		t.Helper()
		cfg, err := Load(append(env, "CSP_DATABASE_URL=postgres://x"))
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	if _, err := load().FieldBox(); err == nil || !strings.Contains(err.Error(), "openssl rand -base64 32") {
		t.Errorf("without a key: %v", err)
	}
	_, err := load("CSP_FIELD_KEY=hunter2hunter2").FieldBox()
	if err == nil || !strings.Contains(err.Error(), "CSP_FIELD_KEY: key 1") || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("a bad key: %v", err)
	}
	file := filepath.Join(t.TempDir(), "field-key")
	if err := os.WriteFile(file, []byte("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if box, err := load("CSP_FIELD_KEY_FILE=" + file).FieldBox(); err != nil || box == nil {
		t.Errorf("from a file: %v", err)
	}
}

func TestSecretNeverPrints(t *testing.T) {
	s := NewSecret("hunter2hunter2")
	cfg := Config{DatabaseURL: s}

	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))
	logger.Info("x", "secret", s, "config", cfg, "nested", struct{ cfg Config }{cfg})
	marshalled, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	outputs := map[string]string{
		"%s":                   fmt.Sprintf("[%s]", s),
		"%v":                   fmt.Sprintf("%v", s),
		"%#v":                  fmt.Sprintf("%#v", s),
		"%+v config":           fmt.Sprintf("%+v", cfg),
		"%+v unexported field": fmt.Sprintf("%+v", struct{ cfg Config }{cfg}),
		"%#v unexported field": fmt.Sprintf("%#v", struct{ cfg Config }{cfg}),
		"slog":                 logged.String(),
		"json":                 string(marshalled),
	}
	for how, out := range outputs {
		if strings.Contains(out, "hunter2") {
			t.Errorf("%s leaks the secret: %s", how, out)
		}
	}
	if s.Reveal() != "hunter2hunter2" || s.Empty() || !NewSecret("").Empty() {
		t.Errorf("Reveal/Empty broken")
	}
}
