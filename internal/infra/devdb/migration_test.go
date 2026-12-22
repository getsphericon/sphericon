package devdb_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/devdb"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ent's diff engine refuses a directory that has migrations and no atlas.sum, and writes one after
// the migration it plans; goose has no use for the file, so the generator works without one and
// leaves none behind.
func TestGenerateMigrationWritesTheNextMigrationAndNoIntegrityFile(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "20260101000000_a.sql"),
		[]byte("-- +goose Up\nSELECT 1;\n\n-- +goose Down\nSELECT 2;\n"), 0o644)
	require.NoError(t, err)
	diffURL := testhelper.EmptyDBURL(t)

	err = devdb.GenerateMigration(t.Context(), dir, diffURL, "next")

	require.NoError(t, err)
	written, err := filepath.Glob(filepath.Join(dir, "*_next.sql"))
	require.NoError(t, err)
	names := lo.Map(written, func(path string, _ int) string {
		_, name, _ := strings.Cut(filepath.Base(path), "_")
		return name
	})
	assert.Equal(t, []string{"next.sql"}, names, "the one migration it plans, after its version")
	assert.NoFileExists(t, filepath.Join(dir, "atlas.sum"))
}

// goose runs each migration in a transaction of its own, and a migration may rely on that: LOCK
// TABLE is refused outside one.
func TestGenerateMigrationRunsEachMigrationInItsTransaction(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "20260101000000_a.sql"),
		[]byte("-- +goose Up\nCREATE TABLE a (id int);\nLOCK TABLE a IN ACCESS EXCLUSIVE MODE;\n\n-- +goose Down\nDROP TABLE a;\n"), 0o644)
	require.NoError(t, err)
	diffURL := testhelper.EmptyDBURL(t)

	err = devdb.GenerateMigration(t.Context(), dir, diffURL, "next")

	require.NoError(t, err)
}

// The committed migrations are the ent schema, so there is nothing to generate from them, again
// and again on one diff database: what a run leaves in it (river's types, goose's version table)
// does not break the next one, and the ent schema is compared the way Postgres stores it (an
// index predicate's `IN (...)` read back as `= ANY (ARRAY[...])` is no change).
func TestGenerateMigrationFindsNothingToGenerateFromTheCommittedMigrations(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "migrations"))))
	diffURL := testhelper.EmptyDBURL(t)

	for _, name := range []string{"first", "again"} {
		err := devdb.GenerateMigration(t.Context(), dir, diffURL, name)

		require.NoError(t, err)
		written, err := filepath.Glob(filepath.Join(dir, "*_"+name+".sql"))
		require.NoError(t, err)
		assert.Empty(t, written)
	}
}

var createdTable = regexp.MustCompile(`CREATE TABLE ("\w+")`)

// migrationsWithout copies the committed migrations into a directory, but those whose SQL contains
// a marker, and the later ones that build on a table such a migration creates: the migrations are
// found by what they write, not by what they are called.
func migrationsWithout(t *testing.T, markers ...string) (dir string, removed int) {
	t.Helper()
	dir = t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "migrations"))))
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	require.NoError(t, err)
	for _, f := range files {
		body, err := os.ReadFile(f)
		require.NoError(t, err)
		if slices.ContainsFunc(markers, func(m string) bool { return strings.Contains(string(body), m) }) {
			require.NoError(t, os.Remove(f))
			removed++
			for _, table := range createdTable.FindAllStringSubmatch(string(body), -1) {
				markers = append(markers, table[1])
			}
		}
	}
	return dir, removed
}

// An edge that declares an owner key (ADR 0250) gets one beside its Workspace key, and its child the
// unique key it needs: from the migrations before the owner keys, the generator writes them for each
// annotated edge. A required edge's key takes its action, an optional one's clears only its own
// column. The migrations to take away are the ones that name an owner key, whatever they are called.
func TestGenerateMigrationWritesTheOwnerKeysOfTheAnnotatedEdges(t *testing.T) {
	dir, removed := migrationsWithout(t, `_owner"`, `"rule_firings_workspace_id_contact_id_id"`)
	require.NotZero(t, removed, "the migrations that add the owner keys")

	err := devdb.GenerateMigration(t.Context(), dir, testhelper.EmptyDBURL(t), "again")

	require.NoError(t, err)
	written, err := filepath.Glob(filepath.Join(dir, "*_again.sql"))
	require.NoError(t, err)
	require.NotEmpty(t, written)
	sql, err := os.ReadFile(written[0])
	require.NoError(t, err)
	up, _, _ := strings.Cut(string(sql), "-- +goose Down")
	assert.Contains(t, up, `CREATE UNIQUE INDEX "automation_versions_workspace_id_automation_id_id" ON "automation_versions" ("workspace_id", "automation_id", "id")`)
	assert.Contains(t, up, `ADD CONSTRAINT "automation_runs_version_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "version_id") REFERENCES "automation_versions" ("workspace_id", "automation_id", "id")`)
	assert.Contains(t, up, `ADD CONSTRAINT "rule_firings_version_id_owner" FOREIGN KEY ("workspace_id", "rule_id", "version_id") REFERENCES "rule_versions" ("workspace_id", "rule_id", "id")`)
	// A required edge's key keeps the Workspace key's action; an optional edge's clears only its column.
	assert.Contains(t, up, `ADD CONSTRAINT "outbound_messages_automation_run_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_run_id)`)
	// An owner key that asks for it cascades an update; every other key keeps NO ACTION (above).
	assert.Contains(t, up, `ADD CONSTRAINT "automation_runs_firing_id_owner" FOREIGN KEY ("workspace_id", "contact_id", "firing_id") REFERENCES "rule_firings" ("workspace_id", "contact_id", "id") ON UPDATE CASCADE ON DELETE SET NULL (firing_id)`)
	assert.NotContains(t, up, `ON UPDATE CASCADE ON DELETE SET NULL (automation_run_id)`)
	// The key's unique parent key is written with it, and nothing but the owner key cascades: the
	// Workspace key of the same column, in the committed migrations, is not written again, so it keeps
	// its NO ACTION.
	assert.Contains(t, up, `CREATE UNIQUE INDEX "rule_firings_workspace_id_contact_id_id" ON "rule_firings" ("workspace_id", "contact_id", "id")`)
	assert.Equal(t, 1, strings.Count(up, "ON UPDATE CASCADE"))
	assert.NotContains(t, up, `"automation_runs_rule_firings_firing"`)
	assert.Contains(t, up, `ADD CONSTRAINT "outbound_messages_broadcast_recipient_id_owner" FOREIGN KEY ("workspace_id", "broadcast_id", "broadcast_recipient_id") REFERENCES "broadcast_recipients" ("workspace_id", "broadcast_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (broadcast_recipient_id)`)
}

func TestGenerateMigrationNeedsADiffDatabase(t *testing.T) {
	err := devdb.GenerateMigration(t.Context(), t.TempDir(), "", "next")

	require.ErrorContains(t, err, "SPHERICON_DIFF_DATABASE_URL is not set")
}
