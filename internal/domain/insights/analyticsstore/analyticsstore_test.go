package analyticsstore_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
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
	m, err := s.OrderMovement().Create().SetOrderID(o.ID).SetKind(orderfactkind.Completed).SetCurrency("USD").SetChange(decimal.NewFromInt(10)).SetOccurredAt(time.Now()).Save(ctx)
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

// subjectsOf are the ids the removals name, nil for a Workspace's.
func subjectsOf(rows []*ent.AnalyticsRemoval) []*int64 {
	return lo.Map(rows, func(r *ent.AnalyticsRemoval, _ int) *int64 { return r.SubjectID })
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
	assert.Equal(t, []*int64{new(int64(42))}, subjectsOf(rows))
	assert.Equal(t, analyticsremovalkind.Contact, rows[0].Kind)
	assert.NotZero(t, rows[0].WrittenXid)
}

func TestAWorkspaceRemovalNamesNoSubject(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	module := testhelper.Module[*analyticsstore.Module](env)

	require.NoError(t, env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		return module.RecordWorkspace(t.Context(), ts)
	}))

	subjects := subjectsOf(removalsOf(t, env, fixtures.AcmeID))
	assert.Equal(t, []*int64{nil}, subjects)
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

	require.ErrorContains(t, err, "the erasure failed")
	left := removalsOf(t, env, fixtures.AcmeID)
	assert.Empty(t, left)
}
