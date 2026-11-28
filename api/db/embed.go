// Package db embeds the SQL migrations so tests and the server share one source.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
