package migrations

import "embed"

// FS contains the versioned SQL migration files applied by internal/migrate.
//
//go:embed *.sql
var FS embed.FS
