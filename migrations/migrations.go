// Package migrations embeds the SQL files, so that the binary carries them.
package migrations

import "embed"

// FS holds the files of this folder; names that are not migrations are ignored.
//
//go:embed *
var FS embed.FS
