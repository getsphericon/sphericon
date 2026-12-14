package testhelper

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ForeignKeyOrphans checks every foreign key of sqlDB against the rows it holds, as VALIDATE
// CONSTRAINT would, and describes each key some row breaks: rows loaded with the keys switched off
// (the fixtures) are checked by nothing else. It does not change the database.
func ForeignKeyOrphans(t *testing.T, sqlDB *sql.DB) []string {
	t.Helper()
	type foreignKey struct{ name, child, parent, childCols, parentCols string }
	var keys []foreignKey
	// raw sql: the foreign keys and their columns are only in the catalog (pg_constraint). A key
	// with a parent (conparentid) is the copy Postgres keeps per partition; its parent covers it.
	rows, err := sqlDB.QueryContext(t.Context(), `SELECT con.conname, con.conrelid::regclass::text, con.confrelid::regclass::text,
	  array_to_string(ARRAY(SELECT quote_ident(a.attname) FROM unnest(con.conkey) WITH ORDINALITY AS k(num, ord)
	    JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.num ORDER BY k.ord), ','),
	  array_to_string(ARRAY(SELECT quote_ident(a.attname) FROM unnest(con.confkey) WITH ORDINALITY AS k(num, ord)
	    JOIN pg_attribute a ON a.attrelid = con.confrelid AND a.attnum = k.num ORDER BY k.ord), ',')
	FROM pg_constraint con JOIN pg_namespace n ON n.oid = con.connamespace
	WHERE n.nspname = 'public' AND con.contype = 'f' AND con.conparentid = 0 ORDER BY con.conname`)
	require.NoError(t, err)
	defer func() {
		closeErr := rows.Close()
		require.NoError(t, closeErr)
	}()
	for rows.Next() {
		var k foreignKey
		scanErr := rows.Scan(&k.name, &k.child, &k.parent, &k.childCols, &k.parentCols)
		require.NoError(t, scanErr)
		keys = append(keys, k)
	}
	rowsErr := rows.Err()
	require.NoError(t, rowsErr)
	require.NotEmpty(t, keys, "the database has foreign keys to check")

	var broken []string
	for _, k := range keys {
		parentCols := strings.Split(k.parentCols, ",")
		var present, match []string
		for i, c := range strings.Split(k.childCols, ",") {
			// MATCH SIMPLE: a key with any column null references nothing.
			present = append(present, "c."+c+" IS NOT NULL")
			match = append(match, "p."+parentCols[i]+" = c."+c)
		}
		var orphans int
		// raw sql: one anti-join per foreign key, built from the catalog; ent models no arbitrary key.
		err := sqlDB.QueryRowContext(t.Context(), fmt.Sprintf(
			"SELECT count(*) FROM %s c WHERE %s AND NOT EXISTS (SELECT 1 FROM %s p WHERE %s)",
			k.child, strings.Join(present, " AND "), k.parent, strings.Join(match, " AND "))).Scan(&orphans)
		require.NoError(t, err)
		if orphans > 0 {
			broken = append(broken, fmt.Sprintf("%s: %d row(s) of %s name no row of %s", k.name, orphans, k.child, k.parent))
		}
	}
	return broken
}

// CompositeWorkspaceKeys are the names the database gives the foreign keys of two columns that
// start with workspace_id: the composite Workspace keys (ADR 0242), sorted.
func CompositeWorkspaceKeys(t *testing.T, sqlDB *sql.DB) []string {
	t.Helper()
	// raw sql: the keys and their columns are only in the catalog (pg_constraint); ent models none of it.
	rows, err := sqlDB.QueryContext(t.Context(), `SELECT con.conname FROM pg_constraint con
	JOIN pg_namespace n ON n.oid = con.connamespace
	JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = con.conkey[1]
	WHERE n.nspname = 'public' AND con.contype = 'f' AND con.conparentid = 0
	AND cardinality(con.conkey) = 2 AND a.attname = 'workspace_id' ORDER BY con.conname`)
	require.NoError(t, err)
	defer func() {
		closeErr := rows.Close()
		require.NoError(t, closeErr)
	}()
	var names []string
	for rows.Next() {
		var name string
		scanErr := rows.Scan(&name)
		require.NoError(t, scanErr)
		names = append(names, name)
	}
	rowsErr := rows.Err()
	require.NoError(t, rowsErr)
	return names
}

// ForeignKeyAction is one foreign key of a table: its name, its child columns and what deleting the
// parent row does to the child, as the catalog spells it (a no action, restrict, cascade, set null or
// set default).
type ForeignKeyAction struct {
	Name     string
	Columns  []string
	OnDelete string
	// Changes is the child columns deleting the parent row can change: the columns a SET NULL (cols)
	// names, else all of Columns.
	Changes []string
}

// ForeignKeyActionsOf is the foreign keys of table (a table of the public schema), by name.
func ForeignKeyActionsOf(t *testing.T, sqlDB *sql.DB, table string) []ForeignKeyAction {
	t.Helper()
	// raw sql: the keys, their columns and their actions are only in the catalog (pg_constraint).
	rows, err := sqlDB.QueryContext(t.Context(), `SELECT con.conname,
	  array_to_string(ARRAY(SELECT a.attname FROM unnest(con.conkey) WITH ORDINALITY AS k(num, ord)
	    JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.num ORDER BY k.ord), ','),
	  array_to_string(ARRAY(SELECT a.attname FROM unnest(con.confdelsetcols) WITH ORDINALITY AS k(num, ord)
	    JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.num ORDER BY k.ord), ','),
	  CASE con.confdeltype WHEN 'a' THEN 'NO ACTION' WHEN 'r' THEN 'RESTRICT' WHEN 'c' THEN 'CASCADE'
	    WHEN 'n' THEN 'SET NULL' WHEN 'd' THEN 'SET DEFAULT' END
	FROM pg_constraint con JOIN pg_namespace n ON n.oid = con.connamespace
	WHERE n.nspname = 'public' AND con.contype = 'f' AND con.conparentid = 0 AND con.conrelid = ('public.' || quote_ident($1))::regclass
	ORDER BY con.conname`, table)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	var keys []ForeignKeyAction
	for rows.Next() {
		var k ForeignKeyAction
		var columns, setColumns string
		require.NoError(t, rows.Scan(&k.Name, &columns, &setColumns, &k.OnDelete))
		k.Columns = strings.Split(columns, ",")
		k.Changes = k.Columns
		if setColumns != "" {
			k.Changes = strings.Split(setColumns, ",")
		}
		keys = append(keys, k)
	}
	require.NoError(t, rows.Err())
	return keys
}
