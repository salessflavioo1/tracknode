// Package db embute as migrations por dialeto. O dialeto ativo é escolhido em cmd/api.
package db

import "embed"

//go:embed migrations/postgres/*.up.sql migrations/mysql/*.up.sql
var Migrations embed.FS
