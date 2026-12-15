// Package migrations embeds the schema migrations. Files are named NNNNN_<module>_<what>.sql; goose
// applies them in number order, and each module owns its own Postgres schema.
package migrations

import "embed"

// FS holds every migration file.
//
//go:embed *.sql
var FS embed.FS
