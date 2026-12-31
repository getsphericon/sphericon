package testhelper

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// What the release after this one stored is in the database while an Instance is upgraded, and after an
// upgrade that was undone (ADR 0368).

// AddLaterFeedTable gives the Workspace's Warehouse feed a table of a later release: a copy of its Events'
// row by that name, due at dueAt.
func (env *TestEnv) AddLaterFeedTable(tb testing.TB, workspaceID int64, name warehousefeedstate.Table, dueAt time.Time) {
	tb.Helper()
	// raw sql: ent refuses a name that this release does not have
	_, err := env.SQLDB.ExecContext(tb.Context(), `
		INSERT INTO warehouse_feed_tables (workspace_id, feed_id, table_name, load_state, removed_xid, removed_last,
			removals_read_at, loaded_xid, loaded_last, history_xid, cluster, next_load_at)
		SELECT workspace_id, feed_id, $1::text, load_state, removed_xid, removed_last,
			removals_read_at, loaded_xid, loaded_last, history_xid, cluster, $2::timestamptz
		FROM warehouse_feed_tables WHERE workspace_id = $3 AND table_name = $4`, name, dueAt, workspaceID, warehousefeedstate.Events)
	require.NoError(tb, err)
}

// SetLaterStartOverReason has the tables of the Workspace's Warehouse feed loaded anew for a reason of a later
// release.
func (env *TestEnv) SetLaterStartOverReason(tb testing.TB, workspaceID int64, reason warehousefeedstate.StartOverReason) {
	tb.Helper()
	// raw sql: ent refuses a reason that this release does not have
	_, err := env.SQLDB.ExecContext(tb.Context(),
		"UPDATE warehouse_feed_tables SET start_over_reason = $1 WHERE workspace_id = $2", reason, workspaceID)
	require.NoError(tb, err)
}
