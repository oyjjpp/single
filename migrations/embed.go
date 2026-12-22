package migrations

import "embed"

// FS contains versioned SQL migration files.
// MySQL scripts stay at the root for existing deployments.
// Other drivers live in postgres/, sqlserver/, and oracle/.
//
//go:embed *.sql postgres/*.sql sqlserver/*.sql oracle/*.sql
var FS embed.FS
