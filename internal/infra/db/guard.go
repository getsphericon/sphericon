package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgerrcode"
	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/schemastate"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
)

// Major is one Major of the schema (ADR 0033): its number, a counter that starts at 1 and grows
// by one with each destructive migration, and its Floor, the last release of the previous
// Major, which is the oldest release that still runs on this schema.
type Major struct {
	Major int
	Floor string
}

// Majors lists every Major this binary knows, oldest first; the last is the Major of its own
// schema. A destructive migration adds an entry here and writes the same pair to the state
// row (a test compares the two). `sphericon upgrade` walks it: the last release of Major N is
// the Floor of Major N+1. The first is where this binary's migrations begin: a database of an
// older Major has no migration to it, and the guard refuses it.
var Majors = []Major{
	// The floor is the last release before the third history collapse (ADR 0047).
	{Major: 7, Floor: "v0.17.0"},
	// Contact imports lost their checkpoint chunk and Sending domain envelopes their SPF include, and the
	// store order deliveries became Business event deliveries.
	{Major: 8, Floor: "v0.18.0"},
	// The columns v0.25.0 had already stopped using are gone: a Broadcast's content of before its Variants, a
	// Connection's system state, the daily buckets of the limiters and the amounts in the minor unit.
	{Major: 9, Floor: "v0.25.0"},
	// What v0.27.0 had already stopped using is gone: the Legal documents, the Consent records made on them, a
	// Sign-up item's title and a Broadcast's pace.
	{Major: 10, Floor: "v0.27.0"},
}

// SchemaState is the state row: the database's Major and the oldest release that still runs
// on it. Only a destructive migration changes it.
type SchemaState struct {
	Major int
	Floor string
}

// stateRow is the id of the one row of the state table, which the first migration inserts.
const stateRow = 1

// initialState is what a database without the row holds, in effect: Major 1, any release.
var initialState = SchemaState{Major: 1, Floor: "v0.0.0"}

// ReadState reads the state row. A database with no row (empty, or made by a release before the
// row existed) is Major 1. It only reads, so a client without the application's hooks (which act
// on writes) reads it as the wiring's would.
func ReadState(ctx context.Context, sqlDB *sql.DB) (SchemaState, error) {
	state, _, err := readState(ctx, sqlDB)
	return state, err
}

// readState is ReadState, and whether the database is empty: none of the app's tables exists yet,
// so its migrations create it at the binary's own Major. A database without the state table is not
// empty for that alone: the releases before the table (v0.1.x) left the app's tables without it,
// and river's migrations, which sort before the init that creates the table with the app's tables,
// create none of them. The Workspace table, which every release's schema has, tells the two apart.
func readState(ctx context.Context, sqlDB *sql.DB) (state SchemaState, empty bool, err error) {
	client := stateClient(sqlDB)
	// Only the columns every release's table has: the guard reads the row before the migrations run.
	row := client.SchemaState.Query().Where(schemastate.ID(stateRow))
	row.Select(schemastate.FieldMajor, schemastate.FieldFloor)
	held, err := row.Only(ctx)
	switch {
	case err == nil:
		return SchemaState{Major: held.Major, Floor: held.Floor}, false, nil
	case IsUndefinedTable(err):
		_, probe := client.Workspace.Query().Exist(ctx)
		switch {
		case probe == nil:
			return initialState, false, nil
		case IsUndefinedTable(probe):
			return initialState, true, nil
		default:
			return SchemaState{}, false, fmt.Errorf("read schema state: look for the app's tables: %w", probe)
		}
	case ent.IsNotFound(err):
		return initialState, false, nil
	default:
		return SchemaState{}, false, fmt.Errorf("read schema state: %w", err)
	}
}

// RefusalError is a start that the guard stops; its message names the remedy.
type RefusalError struct {
	message string
}

func (r *RefusalError) Error() string { return r.message }

// Guard decides at start whether this binary may run on the database (ADR 0033).
type Guard struct {
	Build buildinfo.Info
	// AutoMigrate says a binary one Major ahead will migrate before it serves.
	AutoMigrate bool
	// AllowPending lets a development build start on a database whose migrations have not run
	// (config.MigratesFromThePage): its requests answer 503 until the error page runs them.
	AllowPending bool
	// Majors is the binary's table; nil means the package's Majors.
	Majors []Major
}

// Check reads the state row and refuses (with a *RefusalError) when the binary cannot run:
//   - the database is of a Major older than the first of the table: no migration of this binary
//     leads from it (the history before was collapsed, ADR 0047), so it needs a new database;
//   - it is older than the floor (a rollback past a removal), whatever the Major;
//   - the database is two or more Majors behind it (a skipped Major): install the last
//     release of the database's Major first;
//   - the database is one Major behind and AutoMigrate is off: run `sphericon migrate`.
//
// A binary of the database's Major, or one Major behind it but not older than the floor (the
// last release of a Major), starts. A build with no release number is never older than a floor.
// An empty database is behind no Major: its migrations create it at the binary's own.
func (g Guard) Check(ctx context.Context, sqlDB *sql.DB) error {
	state, empty, err := readState(ctx, sqlDB)
	if err != nil {
		return err
	}
	majors := g.Majors
	if majors == nil {
		majors = Majors
	}
	own := majors[len(majors)-1].Major
	if empty {
		state = SchemaState{Major: own}
	}
	who := fmt.Sprintf("sphericon %s (commit %s, built %s)", g.Build.Version, g.Build.Commit, g.Build.Date)
	tail := " Upgrade guide: " + docslinks.Upgrading

	if first := majors[0].Major; state.Major < first {
		return &RefusalError{message: fmt.Sprintf(
			"%s cannot run on this database: it is at Major %d, and this binary's migrations begin at Major %d, so no release upgrades it. "+
				"Back it up and run on a new database (in development `mise run db:reset`).%s",
			who, state.Major, first, tail)}
	}
	if v := buildinfo.Semver(g.Build.Version); semver.IsValid(v) && semver.IsValid(state.Floor) && semver.Compare(v, state.Floor) < 0 {
		return &RefusalError{message: fmt.Sprintf(
			"%s is older than the database allows: its schema is Major %d and needs %s or newer.%s",
			who, state.Major, state.Floor, tail)}
	}
	switch behind := own - state.Major; {
	case behind >= 2:
		needs := ""
		for _, m := range majors {
			if m.Major == state.Major+1 {
				needs = m.Floor
			}
		}
		return &RefusalError{message: fmt.Sprintf(
			"%s skipped a Major: the database is at Major %d and this binary at Major %d; install %s first, then upgrade again.%s",
			who, state.Major, own, needs, tail)}
	case behind == 1 && !g.AutoMigrate && !g.AllowPending:
		return &RefusalError{message: fmt.Sprintf(
			"%s is one Major ahead of the database (Major %d, binary Major %d): run `sphericon migrate`, or set SPHERICON_DB_AUTO_MIGRATE=true.%s",
			who, state.Major, own, tail)}
	}
	if !g.AutoMigrate {
		pending, err := pendingMigrations(ctx, sqlDB)
		if err != nil {
			return err
		}
		switch {
		case pending > 0 && g.AllowPending:
			slog.WarnContext(ctx, "starting on a database that has not run its migrations; requests answer 503 until they run",
				"pending", pending)
		case pending > 0:
			return &RefusalError{message: fmt.Sprintf(
				"%s needs %d migration(s) the database has not run: run `sphericon migrate` (in development `mise run db:migrate`), or set SPHERICON_DB_AUTO_MIGRATE=true.%s",
				who, pending, tail)}
		}
	}
	return nil
}

func pendingMigrations(ctx context.Context, sqlDB *sql.DB) (int, error) {
	st, err := embeddedStatus(ctx, sqlDB)
	if err != nil {
		return 0, fmt.Errorf("read pending migrations: %w", err)
	}
	return len(st.Pending), nil
}

// IsUndefinedTable reports whether err is Postgres' answer to a query on a table that does not exist,
// as on a database whose migrations have not run.
func IsUndefinedTable(err error) bool {
	pgErr, ok := errors.AsType[sqlStateError](err)
	return ok && pgErr.SQLState() == pgerrcode.UndefinedTable
}

// sqlStateError is an error that carries a Postgres SQLSTATE, whichever driver raised it.
type sqlStateError interface {
	error
	SQLState() string
}
