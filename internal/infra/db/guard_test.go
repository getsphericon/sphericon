package db_test

import (
	"database/sql"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sphericon "github.com/getsphericon/sphericon"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Releases a build can be, relative to any floor the migrations leave: older than every floor, and
// newer than every floor and than the later Majors' floors below.
const (
	olderBuild = "v0.0.1"
	newerBuild = "v999.0.0"
)

// migrated is an empty database as the migrations leave it, and the state they leave: the Major and
// floor the database "was left at". Each test declares the binary's table around that state.
func migrated(t *testing.T) (*sql.DB, db.SchemaState) {
	t.Helper()
	sqlDB := openEmpty(t)
	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)
	return sqlDB, heldState(t, sqlDB)
}

// tableFrom is a binary's table of Majors: the held Major and `ahead` later ones, the held Major with its
// own floor and each later one with a floor of its own, as the release that ends the Major before it.
func tableFrom(held db.SchemaState, ahead int) []db.Major {
	table := []db.Major{{Major: held.Major, Floor: held.Floor}}
	for m := held.Major + 1; m <= held.Major+ahead; m++ {
		table = append(table, db.Major{Major: m, Floor: later(m - held.Major)})
	}
	return table
}

// later is the floor of the Major n after the held one: above every floor the migrations write.
func later(n int) string { return fmt.Sprintf("v%d.0.0", 900+n) }

func guard(version string, autoMigrate bool, majors []db.Major) db.Guard {
	return db.Guard{
		Build:       buildinfo.Info{Version: version, Commit: "abc1234", Date: "2026-10-18T10:00:00Z"},
		AutoMigrate: autoMigrate,
		Majors:      majors,
	}
}

func heldState(t *testing.T, sqlDB *sql.DB) db.SchemaState {
	t.Helper()
	st, err := db.ReadState(t.Context(), sqlDB)
	require.NoError(t, err)
	return st
}

// The migrations leave the state row, and the binary's table of Majors ends at the Major and the
// floor they write.
func TestMigrateLeavesTheSchemaStateRowTheBinaryExpects(t *testing.T) {
	sqlDB := openEmpty(t)
	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	st := heldState(t, sqlDB)
	last := db.Majors[len(db.Majors)-1]
	assert.Equal(t, db.SchemaState(last), st)
}

func TestGuardLetsABinaryOfTheDatabasesMajorStart(t *testing.T) {
	sqlDB, was := migrated(t)

	require.NoError(t, guard(newerBuild, false, tableFrom(was, 0)).Check(t.Context(), sqlDB))
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

func TestGuardRefusesABinaryOlderThanTheFloorAndNamesTheRelease(t *testing.T) {
	sqlDB, was := migrated(t)

	err := guard(olderBuild, false, tableFrom(was, 0)).Check(t.Context(), sqlDB)

	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "sphericon "+olderBuild+" (commit abc1234, built 2026-10-18T10:00:00Z)")
	assert.Contains(t, err.Error(), was.Floor+" or newer")
	assert.Contains(t, err.Error(), docslinks.Upgrading)
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

// The release build names the version without the leading "v" (.goreleaser.yaml); the floor has it.
func TestGuardComparesTheVersionAsTheReleaseBuildNamesItWithTheFloor(t *testing.T) {
	sqlDB, was := migrated(t)

	err := guard(buildinfo.Bare(olderBuild), false, tableFrom(was, 0)).Check(t.Context(), sqlDB)

	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), was.Floor+" or newer")

	err = guard(buildinfo.Bare(was.Floor), false, tableFrom(was, 0)).Check(t.Context(), sqlDB)
	require.NoError(t, err)
}

// The last release of a Major is the floor of the next one: it runs on the next schema.
func TestGuardLetsTheLastReleaseOfAMajorStartOnTheNextMajorsSchema(t *testing.T) {
	sqlDB, was := migrated(t)

	require.NoError(t, guard(was.Floor, false, tableFrom(was, 0)).Check(t.Context(), sqlDB))
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

func TestGuardRefusesASkippedMajorAndNamesTheReleaseToInstallFirst(t *testing.T) {
	sqlDB, was := migrated(t)

	err := guard(newerBuild, true, tableFrom(was, 2)).Check(t.Context(), sqlDB)

	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "install "+later(1)+" first")
	assert.Contains(t, err.Error(), "sphericon "+newerBuild+" (commit abc1234")
	assert.Contains(t, err.Error(), docslinks.Upgrading)
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

func TestGuardRefusesOneMajorAheadAndNamesMigrateUnlessAutoMigrateIsOn(t *testing.T) {
	sqlDB, was := migrated(t)
	table := tableFrom(was, 1)

	err := guard(newerBuild, false, table).Check(t.Context(), sqlDB)
	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "sphericon migrate")
	assert.Contains(t, err.Error(), "sphericon "+newerBuild+" (commit abc1234")
	assert.Contains(t, err.Error(), docslinks.Upgrading)

	require.NoError(t, guard(newerBuild, true, table).Check(t.Context(), sqlDB))
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

func TestGuardRefusesPendingMigrationsAndNamesMigrateUnlessAutoMigrateIsOn(t *testing.T) {
	sqlDB := openEmpty(t)
	// The database has run one migration of its own, so every embedded one is still to run.
	_, err := db.MigrateFS(t.Context(), sqlDB, fstest.MapFS{
		"20200101000000_one.sql": {Data: []byte("-- +goose Up\nSELECT 1;\n")},
	})
	require.NoError(t, err)
	g := guard(newerBuild, false, db.Majors[len(db.Majors)-1:])

	err = g.Check(t.Context(), sqlDB)
	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "migration(s) the database has not run")
	assert.Contains(t, err.Error(), "mise run db:migrate")

	g.AutoMigrate = true
	require.NoError(t, g.Check(t.Context(), sqlDB))

	// A development build starts anyway: its error page runs them.
	g.AutoMigrate, g.AllowPending = false, true
	require.NoError(t, g.Check(t.Context(), sqlDB))
}

// An empty database is behind no Major: migrating creates it at the binary's own, so a new
// Instance installs the latest release directly, with no release of an older Major first.
func TestGuardLetsAnyBinaryMigrateAnEmptyDatabase(t *testing.T) {
	sqlDB := openEmpty(t)

	err := guard(newerBuild, true, db.Majors).Check(t.Context(), sqlDB)

	require.NoError(t, err)
}

// A database of a Major older than the first of the binary's table has no migration to the
// binary's schema (the history before it was collapsed): it is refused, auto-migrate or not, and
// left as it is, never migrated over.
func TestGuardRefusesADatabaseOfAMajorBeforeTheTableAndNamesANewDatabase(t *testing.T) {
	sqlDB, was := migrated(t)
	collapsed := tableFrom(was, 1)[1:]

	for _, g := range []db.Guard{
		{Build: guard(newerBuild, true, nil).Build, AutoMigrate: true, Majors: collapsed},
		{Build: guard("dev", false, nil).Build, AllowPending: true, Majors: collapsed},
	} {
		err := g.Check(t.Context(), sqlDB)

		var refusal *db.RefusalError
		require.ErrorAs(t, err, &refusal)
		assert.Contains(t, err.Error(), fmt.Sprintf("it is at Major %d, and this binary's migrations begin at Major %d", was.Major, was.Major+1))
		assert.Contains(t, err.Error(), "mise run db:reset")
		assert.Contains(t, err.Error(), docslinks.Upgrading)
	}
	held := heldState(t, sqlDB)
	assert.Equal(t, was, held)
}

// releaseLeft is the migration set that reproduces the database an older release left: the schema
// state table as the real init migration declares it (read from the embedded migrations, not
// copied) and the state row that release's migration wrote, at the Major and floor it held. No
// migrated database can be at an older Major, so the guard's input is built this way.
func releaseLeft(t *testing.T, major int, floor string) fstest.MapFS {
	t.Helper()
	init, err := fs.ReadFile(sphericon.MigrationsFS, "migrations/20261222185033_init.sql")
	require.NoError(t, err)
	ddl, found := lo.Find(strings.Split(string(init), "\n"), func(line string) bool {
		return strings.HasPrefix(line, `CREATE TABLE "schema_state"`)
	})
	require.True(t, found, "the init migration declares the schema_state table")
	return fstest.MapFS{
		"20200101000000_release.sql": {Data: []byte("-- +goose Up\n" + ddl + "\n" +
			fmt.Sprintf("INSERT INTO \"schema_state\" (\"id\", \"major\", \"floor\") VALUES (1, %d, '%s');\n", major, floor))},
	}
}

// The binary refuses the previous baseline even with auto-migrate on. The database is built as that
// release left it: a state table holding Major 6 and v0.12.0.
func TestGuardRefusesADatabaseFromBeforeTheCollapse(t *testing.T) {
	sqlDB := openEmpty(t)
	_, err := db.MigrateFS(t.Context(), sqlDB, releaseLeft(t, 6, "v0.12.0"))
	require.NoError(t, err)

	err = db.Guard{Build: buildinfo.Info{Version: "dev"}, AutoMigrate: true}.Check(t.Context(), sqlDB)

	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "it is at Major 6, and this binary's migrations begin at Major 7")
}

// A database from before the state table (the releases before it, v0.1.x) holds the app's tables
// and no state row: it is Major 1, not an empty database to migrate, so `migrate` refuses it and
// applies nothing.
func TestMigrateRefusesADatabaseFromBeforeTheStateTableAndAppliesNothing(t *testing.T) {
	url := testhelper.EmptyDBURL(t)
	sqlDB, err := sql.Open("pgx", url)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "sqlDB") })
	_, err = db.MigrateFS(t.Context(), sqlDB, fstest.MapFS{
		"20200101000000_v01.sql": {Data: []byte("-- +goose Up\nCREATE TABLE \"workspaces\" (\"id\" bigint PRIMARY KEY);\n")},
	})
	require.NoError(t, err)

	_, err = db.ApplyMigrations(t.Context(), url)

	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "it is at Major 1")
	st, err := db.Status(t.Context(), sqlDB)
	require.NoError(t, err)
	assert.Zero(t, st.Current, "no migration ran")
}

// A build with no release (go run, a dev image) is never older than a floor.
func TestGuardLetsADevelopmentBuildStart(t *testing.T) {
	sqlDB, was := migrated(t)

	require.NoError(t, guard("dev", false, tableFrom(was, 0)).Check(t.Context(), sqlDB))
}

// A database from before the state row has no table: it is Major 1.
func TestReadStateOnADatabaseWithoutTheRowIsMajorOne(t *testing.T) {
	sqlDB := openEmpty(t)

	held := heldState(t, sqlDB)
	assert.Equal(t, db.SchemaState{Major: 1, Floor: "v0.0.0"}, held)
}
