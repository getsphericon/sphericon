package postgres_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestLockTxIsReleasedWhenTheTransactionEnds(t *testing.T) {
	db := testhelper.RealDB(t)
	first, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	require.NoError(t, postgres.LockTx(t.Context(), first, 7))
	require.NoError(t, first.Commit())

	second, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = second.Rollback() })

	require.NoError(t, postgres.LockTx(t.Context(), second, 7))
}

// A row written by a transaction still open is not below the horizon, so a reader that stops there
// does not pass it; it is below soon after the transaction commits (ADR 0347), not always at the first
// read (see safeHorizon).
func TestARowOfATransactionStillOpenIsAboveTheHorizonUntilItCommits(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	var xid uint64

	release := env.HoldOpen(t, scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		// test writes: a row whose transaction the test holds open
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		xid = e.WrittenXid
		return err
	})
	open, err := postgres.SafeHorizon(t.Context(), env.Unscoped)
	require.NoError(t, err)
	assert.LessOrEqual(t, open, xid, "an open transaction holds the horizon at or below its row")

	release()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		settled, err := postgres.SafeHorizon(t.Context(), env.Unscoped)
		require.NoError(c, err)
		assert.Less(c, xid, settled, "its row is settled once it commits")
	}, 10*time.Second, 10*time.Millisecond)
}

// A read above a row does not bind the next one (see safeHorizon), so a reader of changes may find the row only later.
// A transaction that keeps its snapshot stands for the one read that the commit falls into, between the snapshot and
// the look at who committed.
func TestACommitInAnotherDatabaseLowersTheReadOfTheHorizonItFallsInto(t *testing.T) {
	db, another := testhelper.RealDB(t), testhelper.RealDB(t)
	older, err := another.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = older.Rollback() })
	olderXID, err := postgres.NewTransactionID(t.Context(), older)
	require.NoError(t, err)
	writer, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	written, err := postgres.NewTransactionID(t.Context(), writer)
	require.NoError(t, err)
	require.NoError(t, writer.Commit())
	var during *sql.Tx
	end := func() {}
	t.Cleanup(func() { end() })
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		end()
		tx, err := db.BeginTx(t.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
		require.NoError(c, err)
		end = func() { _ = tx.Rollback() }
		passed, err := postgres.SafeHorizon(t.Context(), tx)
		require.NoError(c, err)
		require.Less(c, written, passed, "what runs in another database does not hold the horizon back")
		during = tx
	}, 10*time.Second, 100*time.Millisecond)

	require.NoError(t, older.Commit())
	lowered, err := postgres.SafeHorizon(t.Context(), during)

	require.NoError(t, err)
	assert.LessOrEqual(t, lowered, olderXID)
}

// The key is the hash's 64 bits as Postgres's bigint takes them, so one over the int64 range is
// negative: every process of the Instance takes the same key.
func TestDestinationKeyIsTheSameBigintForEveryProcess(t *testing.T) {
	key := postgres.DestinationKey("frequency-cap", 7, "email", "bob@example.com")

	assert.Equal(t, int64(-1375614579525258447), key)
}
