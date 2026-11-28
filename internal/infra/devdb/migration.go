package devdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"

	"ariga.io/atlas/sql/postgres"
	atlas "ariga.io/atlas/sql/schema"
	"ariga.io/atlas/sql/sqlclient"
	"ariga.io/atlas/sql/sqltool"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql/schema"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/getsphericon/sphericon/ent/migrate"
	entschema "github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// normalSchema is the scratch schema of the diff database the ent schema is normalized in: Atlas
// creates the ent tables there and reads them back the way Postgres stores them, and it does so
// only in a schema that holds no table.
const normalSchema = "ent_normal"

// GenerateMigration writes the next migration, named name, from the ent schema into dir. goose
// applies the migrations in dir to the scratch database diffURL, as it applies them everywhere
// else (each in a transaction of its own unless it says NO TRANSACTION), and ent's own
// versioned-migration engine (the Atlas library, no Atlas binary) diffs the schema against that
// database and writes the SQL file (no atlas.sum: see sumlessDir). ent's replay mode is not used:
// it runs the files outside any transaction, and what it leaves behind on a failure (a type, a
// function) breaks the next run.
func GenerateMigration(ctx context.Context, dir, diffURL, name string) (err error) {
	// The diff engine opens the diff URL with the "postgres" driver name; pgx registers itself
	// as "pgx", so alias it (guarded: registering twice panics).
	if !slices.Contains(sql.Drivers(), "postgres") {
		sql.Register("postgres", stdlib.GetDefaultDriver())
	}
	if diffURL == "" {
		return errors.New("SPHERICON_DIFF_DATABASE_URL is not set (the diff database migrations are generated against)")
	}
	diffDB, err := sql.Open("pgx", diffURL)
	if err != nil {
		return fmt.Errorf("open the diff database: %w", err)
	}
	defer func() {
		if closeErr := diffDB.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close the diff database: %w", closeErr)
		}
	}()
	if err := applyMigrations(ctx, dir, diffDB); err != nil {
		return err
	}
	stored, err := setNullActions(ctx, diffDB)
	if err != nil {
		return err
	}
	gooseDir, err := sqltool.NewGooseDir(dir)
	if err != nil {
		return fmt.Errorf("open migrations dir: %w", err)
	}
	normal, err := sqlclient.Open(ctx, diffURL, sqlclient.OpenSchema(normalSchema))
	if err != nil {
		return fmt.Errorf("open the diff database: %w", err)
	}
	defer func() {
		if closeErr := normal.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close the diff database: %w", closeErr)
		}
	}()
	normalizer, ok := normal.Driver.(atlas.Normalizer)
	if !ok {
		return errors.New("the diff database's driver cannot normalize a schema")
	}
	// Inspect mode reads only the tables the ent schema names, so goose's version table, river's
	// tables are not in the diff.
	if err := migrate.NamedDiff(ctx, diffURL, name,
		schema.WithDir(sumlessDir{gooseDir}),
		schema.WithMigrationMode(schema.ModeInspect),
		schema.WithDiffHook(normalized(ctx, normalizer, stored)),
		// A removal is a destructive migration (ADR 0033): written here, guarded by hand.
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
		schema.WithDialect(dialect.Postgres),
		schema.WithFormatter(sqltool.GooseFormatter),
	); err != nil {
		return fmt.Errorf("generate migration: %w", err)
	}
	return nil
}

// normalized diffs the database against the ent schema as Postgres would store it. Postgres
// rewrites what it keeps (an index predicate's `IN (...)` comes back as `= ANY (ARRAY[...])`), so
// the schema as ent writes it differs from the same schema read back, and every such difference
// would land in the migration.
//
// It also applies tenantKeys and withNullsNotDistinct to the ent schema, and puts back the column a composite SET NULL key
// clears on both sides, which Atlas reads as a bare SET NULL: on the database's from stored, on the
// ent schema's from tenantKeys.
func normalized(ctx context.Context, n atlas.Normalizer, stored map[string]atlas.ReferenceOption) schema.DiffHook {
	return func(next schema.Differ) schema.Differ {
		return schema.DiffFunc(func(current, desired *atlas.Schema) ([]atlas.Change, error) {
			actions := tenantKeys(desired)
			withNullsNotDistinct(desired)
			normal, err := n.NormalizeSchema(ctx, desired)
			if err != nil {
				return nil, fmt.Errorf("normalize the ent schema: %w", err)
			}
			withSetNullColumns(normal, actions)
			withSetNullColumns(current, stored)
			return next.Diff(current, normal)
		})
	}
}

// applyMigrations empties the diff database, whatever an earlier run left in it, and applies the
// migrations in dir to it with goose. It fails with the task that creates the diff database when
// it is not there.
func applyMigrations(ctx context.Context, dir string, diffDB *sql.DB) error {
	if err := diffDB.PingContext(ctx); err != nil {
		return fmt.Errorf("the diff database (SPHERICON_DIFF_DATABASE_URL) is not reachable, run `mise run db:up` to create it: %w", err)
	}
	// raw sql: emptying a scratch database is a schema command, not a table operation.
	if _, err := diffDB.ExecContext(ctx, "DROP SCHEMA IF EXISTS "+normalSchema+" CASCADE; DROP SCHEMA public CASCADE; "+
		"CREATE SCHEMA public; CREATE SCHEMA "+normalSchema); err != nil {
		return fmt.Errorf("empty the diff database: %w", err)
	}
	if _, err := db.MigrateFS(ctx, diffDB, os.DirFS(dir)); err != nil {
		return fmt.Errorf("apply the migrations to the diff database: %w", err)
	}
	return nil
}

// setNullActions is the delete action of every foreign key of the diff database that clears only
// some of its columns (ON DELETE SET NULL (x_id)), by the key's name: Atlas reads such a key as a
// bare SET NULL.
func setNullActions(ctx context.Context, diffDB *sql.DB) (_ map[string]atlas.ReferenceOption, err error) {
	// raw sql: the columns a SET NULL clears are only in the catalog (pg_constraint.confdelsetcols).
	rows, err := diffDB.QueryContext(ctx, `SELECT con.conname,
	  array_to_string(ARRAY(SELECT a.attname FROM unnest(con.confdelsetcols) WITH ORDINALITY AS k(num, ord)
	    JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.num ORDER BY k.ord), ', ')
	FROM pg_constraint con JOIN pg_namespace n ON n.oid = con.connamespace
	WHERE n.nspname = 'public' AND con.contype = 'f' AND con.confdelsetcols IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("read the SET NULL columns: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	out := map[string]atlas.ReferenceOption{}
	for rows.Next() {
		var name, columns string
		if err := rows.Scan(&name, &columns); err != nil {
			return nil, fmt.Errorf("read the SET NULL columns: %w", err)
		}
		out[name] = setNullOf(columns)
	}
	return out, rows.Err()
}

// withNullsNotDistinct makes the unique indexes the ent schema names
// (entschema.NullsNotDistinctIndexes) count their NULLs as one value, which ent's index annotation
// cannot say.
func withNullsNotDistinct(s *atlas.Schema) {
	names := entschema.NullsNotDistinctIndexes()
	for _, t := range s.Tables {
		for _, idx := range t.Indexes {
			if idx.Unique && slices.Contains(names, idx.Name) {
				idx.AddAttrs(&postgres.IndexNullsDistinct{V: false})
			}
		}
	}
}
