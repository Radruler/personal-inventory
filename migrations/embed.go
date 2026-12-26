// Package migrations embeds the numbered SQL migrations. New schema changes
// are added as NNN_name.sql; each bumps schema_version (see CLAUDE.md).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
