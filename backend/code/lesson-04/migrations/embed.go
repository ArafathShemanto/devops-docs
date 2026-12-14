// Package migrations holds the SQL files that build the database, one
// numbered file per change. They are built into the binary, so the app
// needs no extra files next to it.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
