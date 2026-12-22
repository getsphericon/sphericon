package analyticsstore_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// writingTransaction is the id of the transaction tx runs in.
func writingTransaction(t *testing.T, tx *ent.Tx) uint64 {
	t.Helper()
	app, ok := tx.Underlying().(*db.Tx)
	require.True(t, ok, "the client runs on the application's driver")
	xid, err := app.XID(t.Context())
	require.NoError(t, err)
	return xid
}

// An Event, an Order and an Order movement record the transaction that wrote them, on insert and on
// every update after it (ADR 0347): the Analytics store loads the rows a transaction wrote.
func TestEventsOrdersAndMovementsCarryTheTransactionThatWroteThem(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()

	insert, err := env.DB.Tx(ctx)
	require.NoError(t, err)
	inserted := writingTransaction(t, insert)
	s := insert.Client().Scoped(fixtures.AcmeID)
	// test writes: the rows whose stamp is the subject
	e, err := s.Event().Create().SetAction("page.viewed").Save(ctx)
	require.NoError(t, err)
	// test writes: the Order whose stamp is the subject
	o, err := s.Order().Create().SetOrderID("analytics-1").SetCurrency("USD").Save(ctx)
	require.NoError(t, err)
	// test writes: the Order movement whose stamp is the subject
	m, err := s.OrderMovement().Create().SetOrderID(o.ID).SetKind(orderfactkind.Completed).SetCurrency("USD").SetAmount(1000).SetOccurredAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, insert.Commit())

	assert.Equal(t, inserted, env.Unscoped.Event.GetX(ctx, e.ID).WrittenXid, "an inserted Event")
	assert.Equal(t, inserted, env.Unscoped.Order.GetX(ctx, o.ID).WrittenXid, "an inserted Order")
	assert.Equal(t, inserted, env.Unscoped.OrderMovement.GetX(ctx, m.ID).WrittenXid, "an inserted Order movement")

	update, err := env.DB.Tx(ctx)
	require.NoError(t, err)
	updated := writingTransaction(t, update)
	require.NotEqual(t, inserted, updated)
	s = update.Client().Scoped(fixtures.AcmeID)
	// test writes: the updates whose stamp is the subject
	require.NoError(t, s.Event().UpdateOneID(e.ID).SetVisitorID("visitor-1").Exec(ctx))
	// test writes: the Order update whose stamp is the subject
	require.NoError(t, s.Order().UpdateOneID(o.ID).SetLines([]map[string]any{{"sku": "a"}}).Exec(ctx))
	// test writes: the Order movement update whose stamp is the subject
	require.NoError(t, s.OrderMovement().UpdateOneID(m.ID).SetUpdatedAt(time.Now()).Exec(ctx))
	require.NoError(t, update.Commit())

	assert.Equal(t, updated, env.Unscoped.Event.GetX(ctx, e.ID).WrittenXid, "an updated Event")
	assert.Equal(t, updated, env.Unscoped.Order.GetX(ctx, o.ID).WrittenXid, "an updated Order")
	assert.Equal(t, updated, env.Unscoped.OrderMovement.GetX(ctx, m.ID).WrittenXid, "an updated Order movement")
}

// A row written by a transaction still open is not below the horizon, so a reader that stops there
// does not pass it; it is below once the transaction commits.
func TestARowOfATransactionStillOpenIsAboveTheHorizonUntilItCommits(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	module := testhelper.Module[*analyticsstore.Module](env)
	var xid uint64

	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: a row whose transaction the test holds open
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		xid = e.WrittenXid
		return err
	})
	open, err := module.Horizon(t.Context(), env.Unscoped)
	require.NoError(t, err)
	assert.LessOrEqual(t, open, xid, "an open transaction holds the horizon at or below its row")

	release()
	settled, err := module.Horizon(t.Context(), env.Unscoped)
	require.NoError(t, err)
	assert.Less(t, xid, settled, "its row is settled once it commits")
}

// contactsOf are the Contacts the removals name, nil for a Workspace's.
func contactsOf(rows []*ent.AnalyticsRemoval) []*int64 {
	return lo.Map(rows, func(r *ent.AnalyticsRemoval, _ int) *int64 { return r.ContactID })
}

func removalsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []*ent.AnalyticsRemoval {
	t.Helper()
	rows, err := env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(workspaceID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

func TestARemovalIsRecordedWithTheTransactionThatCommittedIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	module := testhelper.Module[*analyticsstore.Module](env)

	require.NoError(t, env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		return module.RecordContact(t.Context(), ts, 42)
	}))

	rows := removalsOf(t, env, fixtures.AcmeID)
	assert.Equal(t, []*int64{lo.ToPtr(int64(42))}, contactsOf(rows))
	assert.NotZero(t, rows[0].WrittenXid)
}

func TestAWorkspaceRemovalNamesNoContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	module := testhelper.Module[*analyticsstore.Module](env)

	require.NoError(t, env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		return module.RecordWorkspace(t.Context(), ts)
	}))

	contacts := contactsOf(removalsOf(t, env, fixtures.AcmeID))
	assert.Equal(t, []*int64{nil}, contacts)
}

func TestARolledBackRemovalLeavesNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	module := testhelper.Module[*analyticsstore.Module](env)

	err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		if err := module.RecordContact(t.Context(), ts, 42); err != nil {
			return err
		}
		return errors.New("the erasure failed")
	})

	require.Error(t, err)
	left := removalsOf(t, env, fixtures.AcmeID)
	assert.Empty(t, left)
}

func TestRemovalsOlderThanThirtyDaysArePruned(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*analyticsstore.Module](env)
	ctx := t.Context()
	// test writes: removals of different ages, the subject of the prune
	env.Unscoped.AnalyticsRemoval.Create().SetWorkspaceID(fixtures.AcmeID).SetCreatedAt(time.Now().Add(-31 * 24 * time.Hour)).ExecX(ctx)
	// test writes: a removal inside its retention, which the prune keeps
	recent := env.Unscoped.AnalyticsRemoval.Create().SetWorkspaceID(fixtures.AcmeID).SetCreatedAt(time.Now().Add(-29 * 24 * time.Hour)).SaveX(ctx)

	pruned, err := module.Prune(ctx, env.Unscoped, 100)

	require.NoError(t, err)
	assert.EqualValues(t, 1, pruned)
	kept := lo.Map(removalsOf(t, env, fixtures.AcmeID), func(r *ent.AnalyticsRemoval, _ int) int64 { return r.ID })
	assert.Equal(t, []int64{recent.ID}, kept)
}
