// Package migrations holds the versioned SQL files. They are embedded, so the
// binary carries its own schema and needs no files next to it.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
