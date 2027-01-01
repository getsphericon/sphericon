package events_test

import (
	"testing"

	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A report that Postgres planned once for any period took several times as long on a large Workspace.
func TestASnapshotsQueriesArePlannedForTheirValues(t *testing.T) {
	env := testhelper.Setup(t)
	bus := testhelper.Module[*events.Bus](env)
	var mode string

	err := bus.WithinSnapshotTx(t.Context(), scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		tx, ok := ts.Underlying()
		require.True(t, ok, "the snapshot is not a transaction")
		var rows sql.Rows
		// raw sql: SHOW is a server command.
		if err := tx.Query(t.Context(), "SHOW plan_cache_mode", []any{}, &rows); err != nil {
			return err
		}
		defer cleanup.Close(rows, "the plan mode")
		var err error
		mode, err = sql.ScanString(rows)
		return err
	})

	require.NoError(t, err)
	assert.Equal(t, "force_custom_plan", mode)
}
