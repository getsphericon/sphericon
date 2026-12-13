package fixtures

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// runMark prefixes the instant a test run's fixtures are dated from in the comment of the shared
// test database.
const runMark = "fixtures dated from "

// ErrNoRun is RunInstant's answer for a test database no run has been marked on: the tests run
// through `mise run test`, whose test database task marks it (MarkRun).
var ErrNoRun = errors.New("the test database names no test run (run the tests with `mise run test`)")

// MarkRun starts a test run on the shared test database sqlDB is connected to: it writes the
// database's clock into the database's comment, and every test process of the run dates its
// fixtures from that instant (RunInstant). The fixtures are then loaded once per run, into the
// template every process clones, rather than once per process; their relative dates count from
// the start of the run.
func MarkRun(ctx context.Context, sqlDB *sql.DB) (time.Time, error) {
	var name string
	var now time.Time
	// raw sql: the database's own name and clock, for the comment below.
	if err := sqlDB.QueryRowContext(ctx, `SELECT current_database(), now()`).Scan(&name, &now); err != nil {
		return time.Time{}, err
	}
	comment := runMark + now.UTC().Format(time.RFC3339Nano)
	// raw sql: COMMENT ON DATABASE is server DDL and takes no parameters.
	_, err := sqlDB.ExecContext(ctx, "COMMENT ON DATABASE "+pgx.Identifier{name}.Sanitize()+" IS '"+comment+"'")
	return now, err
}

// RunInstant is the instant MarkRun wrote on the shared test database sqlDB is connected to.
// It is read from the database, not from the environment or a file: go test keys a cached test
// result by the variables and files a test reads, and an instant of every run would void them all.
func RunInstant(ctx context.Context, sqlDB *sql.DB) (time.Time, error) {
	var comment sql.NullString
	// raw sql: a database's comment is a catalog read; ent models tables, not databases.
	err := sqlDB.QueryRowContext(ctx,
		`SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = current_database()`).Scan(&comment)
	if err != nil {
		return time.Time{}, err
	}
	at, ok := strings.CutPrefix(comment.String, runMark)
	if !ok {
		return time.Time{}, ErrNoRun
	}
	instant, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return time.Time{}, fmt.Errorf("the test run's instant %q: %w", at, err)
	}
	return instant, nil
}
