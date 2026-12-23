package testhelper

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// ColumnsOf is the names of the table's columns, in their order in the table.
func ColumnsOf(t *testing.T, sqlDB *sql.DB, table string) []string {
	t.Helper()
	// raw sql: reads information_schema, which is not an ent entity.
	rows, err := sqlDB.QueryContext(t.Context(),
		`SELECT column_name FROM information_schema.columns WHERE table_name = $1 ORDER BY ordinal_position`, table)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	return names
}

// ConstraintTables maps each declared foreign key and each unique index of the public schema that is no primary key, and holds no
// primary key's columns either, to its table: such a key (the Workspace's (workspace_id, id)) can no
// more be broken than the primary key. A unique constraint is an index too, and Postgres reports a
// violation by the index's name.
func ConstraintTables(t *testing.T, sqlDB *sql.DB, declared []string) map[string]string {
	t.Helper()
	// raw sql: reads the PostgreSQL catalogs for indexes and foreign keys.
	rows, err := sqlDB.QueryContext(t.Context(), `
		SELECT i.relname, c.relname FROM pg_index x
		JOIN pg_class i ON i.oid = x.indexrelid
		JOIN pg_class c ON c.oid = x.indrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE x.indisunique AND NOT x.indisprimary AND n.nspname = 'public'
		  AND NOT EXISTS (SELECT 1 FROM pg_index p WHERE p.indrelid = x.indrelid AND p.indisprimary
		    AND p.indkey::int2[] <@ x.indkey::int2[])
		UNION ALL
		SELECT f.conname, c.relname FROM pg_constraint f
		JOIN pg_class c ON c.oid = f.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE f.contype = 'f' AND n.nspname = 'public' AND f.conname::text = ANY($1::text[])`, declared)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var index, table string
		require.NoError(t, rows.Scan(&index, &table))
		out[index] = table
	}
	require.NoError(t, rows.Err())
	require.NotEmpty(t, out)
	return out
}

// IndexIsValid reports whether the index is valid: one built CONCURRENTLY that failed midway
// stays behind invalid.
func IndexIsValid(t *testing.T, sqlDB *sql.DB, index string) bool {
	t.Helper()
	var valid bool
	// raw sql: reads the PostgreSQL catalogs for indexes and foreign keys.
	require.NoError(t, sqlDB.QueryRowContext(t.Context(),
		`SELECT indisvalid FROM pg_index WHERE indexrelid = $1::regclass`, index).Scan(&valid))
	return valid
}

// HoldInTransaction runs statement in a transaction of its own on sqlDB and keeps the transaction
// open, with the locks the statement took, until the returned release is called (or the test ends).
func HoldInTransaction(t *testing.T, sqlDB *sql.DB, statement string) (release func()) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context()) // the release may run in the cleanup, after the test's context ends
	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	// raw sql: the statement is the lock its caller's test holds (a LOCK TABLE), which ent cannot express.
	_, err = tx.ExecContext(ctx, statement)
	require.NoError(t, err)
	release = sync.OnceFunc(func() { require.NoError(t, tx.Commit()) })
	t.Cleanup(release)
	return release
}

// HoldAdvisoryLock takes the advisory lock key in a transaction of its own on sqlDB and holds it
// until the returned release is called (or the test ends). It returns the pid of the session that
// holds it, which a report of the lock's holder names.
func HoldAdvisoryLock(tb testing.TB, sqlDB *sql.DB, key int64) (pid int, release func()) {
	tb.Helper()
	ctx := context.WithoutCancel(tb.Context()) // the release may run in the cleanup, after the test's context ends
	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(tb, err)
	err = postgres.LockTx(ctx, tx, key)
	require.NoError(tb, err)
	pid, err = postgres.BackendPID(ctx, tx)
	require.NoError(tb, err)
	release = sync.OnceFunc(func() { require.NoError(tb, tx.Commit()) })
	tb.Cleanup(release)
	return pid, release
}

// CountRows counts the rows of table, within ctx's limit: a probe of whether a query of the table
// waits behind a lock.
func CountRows(ctx context.Context, sqlDB *sql.DB, table string) (int, error) {
	var n int
	// raw sql: the table is one a test of the schema's runner creates, which ent does not know.
	err := sqlDB.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&n)
	return n, err
}

// TablesHolding is the names of the app's tables with a row that holds text anywhere, in order: in a text or
// JSON column in any letter case, or in the bytes of a binary one. River's tables are left out: a job
// keeps its args until River cleans it up. A digest or a sealed value of the text is not found.
func TablesHolding(t *testing.T, sqlDB *sql.DB, text string) []string {
	t.Helper()
	// raw sql: reads information_schema, which is not an ent entity.
	rows, err := sqlDB.QueryContext(t.Context(), `SELECT quote_ident(table_name) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND table_name NOT LIKE 'river\_%'
		ORDER BY table_name`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var tables []string
	for rows.Next() {
		var table string
		require.NoError(t, rows.Scan(&table))
		tables = append(tables, table)
	}
	require.NoError(t, rows.Err())
	require.NotEmpty(t, tables)

	var holding []string
	for _, table := range tables {
		var held bool
		// raw sql: the search covers every column of every table, one no list of entities names included.
		err := sqlDB.QueryRowContext(t.Context(), `SELECT EXISTS (SELECT 1 FROM `+table+` AS r WHERE
			position(lower($1) IN lower(r::text)) > 0 OR position(encode(convert_to($1, 'UTF8'), 'hex') IN r::text) > 0)`, text).Scan(&held)
		require.NoError(t, err)
		if held {
			holding = append(holding, table)
		}
	}
	return holding
}
