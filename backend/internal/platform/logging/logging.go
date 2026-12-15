// Package logging builds the process logger.
package logging

import (
	"io"
	"log/slog"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

// New returns a logger writing JSON or text lines at the given level. Callers point it at stderr, so
// stdout stays free for command output such as `migrate status`; container runtimes collect both.
func New(w io.Writer, level slog.Level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	if format == config.FormatText {
		return slog.New(slog.NewTextHandler(w, opts))
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}
