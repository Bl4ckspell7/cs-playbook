package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	urlFile := filepath.Join(dir, "db-url")
	if err := os.WriteFile(urlFile, []byte("postgres://from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// want leaves DatabaseURL empty; wantURL is compared through Reveal.
	tests := []struct {
		name    string
		env     []string
		wantURL string
		want    Config
		wantErr string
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
			got.DatabaseURL = Secret{}
			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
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
