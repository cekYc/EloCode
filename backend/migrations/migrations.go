// Package migrations embeds the SQL files that create the database schema.
//
// The server runs all of them in name order on every start, so each file must be
// safe to run again (IF NOT EXISTS and the like).
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
