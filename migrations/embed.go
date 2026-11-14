// Package migrations embeds the SQL migration files so the binary is
// self-contained (the runtime image has no migrations directory).
package migrations

import "embed"

// FS holds the NNNNNN_name.{up,down}.sql files.
//
//go:embed *.sql
var FS embed.FS
