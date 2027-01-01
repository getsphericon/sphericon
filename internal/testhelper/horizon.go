package testhelper

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// WaitPastHorizon waits until every later read of the horizon is above all that was committed before the call, so
// that a reader of changes takes it whenever it reads. One read above a row does not bind the next: a transaction of
// another database, and the tests share one server, can lower it (the comment on safeHorizon in
// internal/infra/postgres). So the wait is for the end of every transaction that has an id by the call, in any
// database. The horizon is read besides, for a VACUUM of this database, which no snapshot lists. A write the test
// itself holds open (HoldOpen) is released first.
//
// It takes no stamp of a row: a row created outside a transaction is returned without one (entclient.WrittenXID).
func (env *TestEnv) WaitPastHorizon(tb testing.TB) {
	tb.Helper()
	env.requireCommitted(tb, "WaitPastHorizon")
	now, err := postgres.NewTransactionID(tb.Context(), env.Unscoped)
	require.NoError(tb, err)
	require.EventuallyWithT(tb, func(c *assert.CollectT) {
		var older bool
		// raw sql: the server's snapshot functions read no table; ent has no query for them.
		err := env.SQLDB.QueryRowContext(tb.Context(),
			`SELECT pg_snapshot_xmin(pg_current_snapshot()) <= $1::text::xid8`, strconv.FormatUint(now, 10)).Scan(&older)
		require.NoError(c, err)
		assert.False(c, older, "a transaction with an id from before the call still runs on the server")
		horizon, err := postgres.SafeHorizon(tb.Context(), env.Unscoped)
		require.NoError(c, err)
		assert.Less(c, now, horizon)
	}, time.Minute, 10*time.Millisecond)
}
