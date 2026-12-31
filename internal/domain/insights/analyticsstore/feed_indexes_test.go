package analyticsstore_test

import (
	"fmt"
	"strings"
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// planOf is PostgreSQL's plan of the query, the statistics of the table brought up to date first.
func planOf(t *testing.T, env *testhelper.TestEnv, table, query string) string {
	t.Helper()
	tx, err := env.DB.Tx(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, tx.Rollback()) }()
	conn, ok := tx.Underlying().(*db.Tx)
	require.True(t, ok, "the client runs on the application's driver")
	// raw sql: ANALYZE is a server command.
	require.NoError(t, conn.Exec(t.Context(), "ANALYZE "+table, []any{}, nil))
	var rows entsql.Rows
	// raw sql: EXPLAIN is a server command.
	require.NoError(t, conn.Query(t.Context(), "EXPLAIN "+query, []any{}, &rows))
	defer cleanup.Close(rows, "the query plan")
	var lines []string
	require.NoError(t, entsql.ScanSlice(rows, &lines))
	return strings.Join(lines, "\n")
}

// A Warehouse feed reads what one Workspace wrote between two transactions (ADR 0417): among the
// writes of others, that read takes the index that starts with the Workspace. The dataset's few new
// writes of Acme lie among its own history, where an index of the Workspace alone would read it
// all, and among Initech's new writes, which an index of the stamp alone would read too.
func TestOneWorkspacesChangesAreReadByTheIndexThatStartsWithIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithFixtureDataset("warehouse-feed-volume"))
	// The dataset's stamps: 5 before the position, 10 at it. No transaction of a load is that old.
	const position, horizon = 10, 11

	for index, table := range map[string]string{
		"contact_workspace_id_written_xid_id":          "contacts",
		"event_workspace_id_written_xid_id":            "events",
		"order_workspace_id_written_xid_id":            "orders",
		"ordermovement_workspace_id_written_xid_id":    "order_movements",
		"analyticsremoval_workspace_id_written_xid_id": "analytics_removals",
		"adspend_workspace_id_written_xid_id":          "ad_spend",
	} {
		t.Run(table, func(t *testing.T) {
			plan := planOf(t, env, table, fmt.Sprintf(
				"SELECT id FROM %s WHERE workspace_id = %d AND written_xid >= '%d'::xid8 AND written_xid < '%d'::xid8 ORDER BY written_xid, id",
				table, fixtures.AcmeID, position, horizon))

			assert.Contains(t, plan, index)
		})
	}
}
