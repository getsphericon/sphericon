package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// appClient is a bare client over the application's driver, without the application's hooks.
func appClient(t *testing.T) *ent.Client {
	t.Helper()
	return ent.NewClient(ent.Driver(db.NewDriver(testhelper.RealDB(t))))
}

// appTx is the application's transaction a client's ent.Tx runs in.
func appTx(t *testing.T, tx *ent.Tx) *db.Tx {
	t.Helper()
	got, ok := tx.Underlying().(*db.Tx)
	require.True(t, ok, "the transaction is the application's")
	return got
}

// work is work before the commit that counts its runs, registers next when it first runs, and
// fails with err.
type work struct {
	runs int
	next func()
	err  error
}

func (w *work) Run(context.Context) error {
	w.runs++
	if w.next != nil && w.runs == 1 {
		w.next()
	}
	return w.err
}

// Work registered under one key runs once, right before the transaction commits, however many
// writes registered it.
func TestWorkRegisteredUnderAKeyRunsOnceBeforeTheCommit(t *testing.T) {
	ctx := t.Context()
	tx, err := appClient(t).Tx(ctx)
	require.NoError(t, err)
	w := &work{}

	for range 3 {
		got := appTx(t, tx).BeforeCommit("key", func() db.PreCommit { return w })
		assert.Same(t, w, got)
	}
	assert.Zero(t, w.runs, "nothing runs before the commit")
	require.NoError(t, tx.Commit())

	assert.Equal(t, 1, w.runs)
}

// Work that work registers while it runs runs too, before the commit.
func TestWorkThatWorkRegistersRunsBeforeTheCommit(t *testing.T) {
	ctx := t.Context()
	tx, err := appClient(t).Tx(ctx)
	require.NoError(t, err)
	second := &work{}
	first := &work{next: func() {
		appTx(t, tx).BeforeCommit("second", func() db.PreCommit { return second })
	}}
	appTx(t, tx).BeforeCommit("first", func() db.PreCommit { return first })

	require.NoError(t, tx.Commit())

	assert.Equal(t, 1, first.runs)
	assert.Equal(t, 1, second.runs)
}

// Work that fails rolls the transaction back: the commit returns its error and nothing the
// transaction wrote is kept.
func TestWorkThatFailsRollsTheTransactionBack(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	boom := errors.New("work failed")
	// test writes: the rollback of this write is the subject
	tx.Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID("before-commit@example.com").SetAction("x").ExecX(ctx)
	appTx(t, tx).BeforeCommit("key", func() db.PreCommit { return &work{err: boom} })

	require.ErrorIs(t, tx.Commit(), boom)

	exists, err := client.Event.Query().Where(event.SubjectID("before-commit@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}

// A value bound to a transaction is bound to that transaction alone.
func TestAValueIsBoundToItsTransaction(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	one, err := client.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = one.Rollback() })
	other, err := client.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = other.Rollback() })
	type key struct{}

	appTx(t, one).Bind(key{}, "value")

	got, ok := appTx(t, one).Bound(key{})
	require.True(t, ok)
	assert.Equal(t, "value", got)
	_, ok = appTx(t, other).Bound(key{})
	assert.False(t, ok)
}
