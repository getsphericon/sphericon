package testhelper

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// BreakMigrationStatus replaces goose's version table with one goose cannot read, so every later
// read of which migrations ran fails, as on a database that stopped answering. The swap is one
// transaction: a check running beside it never sees the table missing and makes it again.
func BreakMigrationStatus(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	// raw sql: goose's version table is not an ent entity.
	_, err := sqlDB.ExecContext(t.Context(),
		"BEGIN; DROP TABLE IF EXISTS goose_db_version; CREATE TABLE goose_db_version (broken int); COMMIT")
	require.NoError(t, err)
}
