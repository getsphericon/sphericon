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

// loaderMark stands between that instant and the loader MarkRun was given.
const loaderMark = ", loaded by "

// ErrNoRun is RunInstant's answer for a test database no run has been marked on: the tests run
// through `mise run test`, whose test database task marks it (MarkRun).
var ErrNoRun = errors.New("the test database names no test run (run the tests with `mise run test`)")

// MarkRun starts a test run on the shared test database sqlDB is connected to: it writes the
// database's clock into the database's comment, and every test process of the run dates its
// fixtures from that instant (RunInstant). The fixtures are then loaded once per run, into the
// template every process clones, rather than once per process; their relative dates count from
// the start of the run.
//
// A run that starts within reuse of the last one, on the same UTC day, keeps its instant and with it
// the template. loader names the code that loads the fixtures: a run of another loader takes an
// instant of its own, since the template does not show what code filled it.
func MarkRun(ctx context.Context, sqlDB *sql.DB, loader string, reuse time.Duration) (time.Time, error) {
	var name string
	var now time.Time
	var comment sql.NullString
	// raw sql: the database's own name, clock and comment, for the comment below.
	err := sqlDB.QueryRowContext(ctx, `SELECT datname, now(), shobj_description(oid, 'pg_database')
		FROM pg_database WHERE datname = current_database()`).Scan(&name, &now, &comment)
	if err != nil {
		return time.Time{}, err
	}
	now = now.UTC()
	// A comment that does not read as a mark is written over, as no comment is.
	if last, by, err := readMark(comment.String); err == nil && by == loader &&
		now.Sub(last) < reuse && last.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return last, nil
	}
	mark := runMark + now.Format(time.RFC3339Nano) + loaderMark + loader
	quoted := strings.ReplaceAll(mark, "'", "''")
	// raw sql: COMMENT ON DATABASE is server DDL and takes no parameters.
	_, err = sqlDB.ExecContext(ctx, "COMMENT ON DATABASE "+pgx.Identifier{name}.Sanitize()+" IS '"+quoted+"'")
	return now, err
}

// readMark is the instant and the loader of the run that comment marks.
func readMark(comment string) (at time.Time, loader string, err error) {
	mark, ok := strings.CutPrefix(comment, runMark)
	if !ok {
		return time.Time{}, "", ErrNoRun
	}
	instant, loader, _ := strings.Cut(mark, loaderMark)
	at, err = time.Parse(time.RFC3339Nano, instant)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("the test run's instant %q: %w", instant, err)
	}
	return at, loader, nil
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
	at, _, err := readMark(comment.String)
	return at, err
}
