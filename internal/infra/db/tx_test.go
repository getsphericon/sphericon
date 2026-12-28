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

// work is work before the commit that writes an Event of subject in tx, after registering next, or
// fails with err.
type work struct {
	tx      *ent.Tx
	subject string
	next    func()
	err     error
}

func (w *work) Run(ctx context.Context) error {
	if w.err != nil {
		return w.err
	}
	if w.next != nil {
		w.next()
	}
	// test writes: the Event the work writes in the transaction is the write whose commit or rollback the test observes
	return testhelper.UnscopedOf(w.tx.Client()).Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID(w.subject).SetAction("x").Exec(ctx)
}

// written is the subjects, among subjects, of the Events c sees, in order, one per Event.
func written(t *testing.T, c *ent.Client, subjects ...string) []string {
	t.Helper()
	got, err := testhelper.UnscopedOf(c).Event.Query().Where(event.SubjectIDIn(subjects...)).Order(ent.Asc(event.FieldSubjectID)).
		Select(event.FieldSubjectID).Strings(t.Context())
	require.NoError(t, err)
	return got
}

// Work registered under one key runs once, right before the transaction commits, however many
// writes registered it, and commits with the transaction.
func TestWorkRegisteredUnderAKeyRunsOnceBeforeTheCommit(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	for range 3 {
		appTx(t, tx).BeforeCommit("key", func() db.PreCommit { return &work{tx: tx, subject: "once@example.com"} })
	}
	before := written(t, tx.Client(), "once@example.com")
	assert.Empty(t, before, "nothing runs before the commit")

	err = tx.Commit()

	require.NoError(t, err)
	after := written(t, client, "once@example.com")
	assert.Equal(t, []string{"once@example.com"}, after)
}

// Work registered by other work while that work runs is run too, before the commit.
func TestWorkThatWorkRegistersRunsBeforeTheCommit(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	second := &work{tx: tx, subject: "second@example.com"}
	first := &work{tx: tx, subject: "first@example.com", next: func() {
		appTx(t, tx).BeforeCommit("second", func() db.PreCommit { return second })
	}}
	appTx(t, tx).BeforeCommit("first", func() db.PreCommit { return first })

	err = tx.Commit()

	require.NoError(t, err)
	got := written(t, client, "first@example.com", "second@example.com")
	assert.Equal(t, []string{"first@example.com", "second@example.com"}, got)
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
	testhelper.UnscopedOf(tx.Client()).Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID("before-commit@example.com").SetAction("x").ExecX(ctx)
	appTx(t, tx).BeforeCommit("key", func() db.PreCommit { return &work{err: boom} })

	err = tx.Commit()

	require.ErrorIs(t, err, boom)
	kept := written(t, client, "before-commit@example.com")
	assert.Empty(t, kept)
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

// What is registered to run after the commit runs once the transaction has committed, in order,
// and not before.
func TestWorkAfterTheCommitRunsOnceTheTransactionCommitted(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	var ran []string
	db.AfterCommit(tx.Client(), func() { ran = append(ran, "first") })
	db.AfterCommit(tx.Client(), func() { ran = append(ran, "second") })
	assert.Empty(t, ran, "nothing runs before the commit")

	require.NoError(t, tx.Commit())

	assert.Equal(t, []string{"first", "second"}, ran)
}

// A transaction that rolls back, or whose commit fails, runs none of it.
func TestWorkAfterTheCommitDoesNotRunForARolledBackTransaction(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	rolledBack, err := client.Tx(ctx)
	require.NoError(t, err)
	failed, err := client.Tx(ctx)
	require.NoError(t, err)
	ran := false
	db.AfterCommit(rolledBack.Client(), func() { ran = true })
	db.AfterCommit(failed.Client(), func() { ran = true })
	appTx(t, failed).BeforeCommit("key", func() db.PreCommit { return &work{err: errors.New("work failed")} })

	require.NoError(t, rolledBack.Rollback())
	require.ErrorContains(t, failed.Commit(), "work failed")

	assert.False(t, ran)
}

// A savepoint that is rolled back takes with it what its writes registered on the transaction and the
// values they bound; what came before it and after it stays.
func TestASavepointRolledBackTakesBackWhatTheTransactionCarriedForIt(t *testing.T) {
	ctx := t.Context()
	client := appClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	carried := appTx(t, tx)
	refused := errors.New("refused")
	type key struct{}
	var ran []string
	register := func(name string) {
		carried.Bind(key{}, name)
		carried.BeforeCommit(name, func() db.PreCommit { return &work{tx: tx, subject: name + "@example.com"} })
		db.AfterCommit(tx.Client(), func() { ran = append(ran, name) })
	}
	register("kept")

	err = tx.Client().Savepoint(ctx, func() error {
		register("undone")
		return refused
	})
	bound, _ := carried.Bound(key{})
	keptErr := tx.Client().Savepoint(ctx, func() error {
		register("later")
		return nil
	})
	commitErr := tx.Commit()

	require.ErrorIs(t, err, refused)
	assert.Equal(t, "kept", bound)
	require.NoError(t, keptErr)
	require.NoError(t, commitErr)
	assert.Equal(t, []string{"kept", "later"}, ran)
	got := written(t, client, "kept@example.com", "undone@example.com", "later@example.com")
	assert.Equal(t, []string{"kept@example.com", "later@example.com"}, got)
}

// Outside a transaction a write is committed already, so the work runs at once.
func TestWorkAfterTheCommitRunsAtOnceOutsideATransaction(t *testing.T) {
	ran := false

	db.AfterCommit(appClient(t), func() { ran = true })

	assert.True(t, ran)
}

// A transaction begun on a context that joined one (WithTx), by Tx or by BeginTx, is the joined
// transaction: its commit and rollback leave it to its owner, and the application's transaction
// is still found through it (db.Of).
func TestATransactionBegunOnAJoinedContextIsTheJoinedOne(t *testing.T) {
	client := appClient(t)
	outer, err := client.Tx(t.Context())
	require.NoError(t, err)
	joinedCtx := db.WithTx(t.Context(), appTx(t, outer))

	viaTx, err := client.Tx(joinedCtx)
	require.NoError(t, err)
	viaBegin, err := client.BeginTx(joinedCtx, nil)
	require.NoError(t, err)

	writeAndRollBack(joinedCtx, t, viaTx)
	writeAndRollBack(joinedCtx, t, viaBegin)
	seenByOwner := written(t, outer.Client(), "joined@example.com")
	assert.Equal(t, []string{"joined@example.com", "joined@example.com"}, seenByOwner, "the owner still sees both writes")
	require.NoError(t, outer.Rollback())
	seenAfter := written(t, client, "joined@example.com")
	assert.Empty(t, seenAfter)
}

// writeAndRollBack writes an Event on tx, a transaction begun on a context that joined another, and
// rolls it back, which leaves the write to the transaction it joined.
func writeAndRollBack(ctx context.Context, t *testing.T, tx *ent.Tx) {
	t.Helper()
	// test writes: the Event the joined transaction writes, then rolls back through its owner, is the subject
	require.NoError(t, testhelper.UnscopedOf(tx.Client()).Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID("joined@example.com").SetAction("x").Exec(ctx))
	require.NoError(t, tx.Rollback(), "a joined transaction's rollback leaves it to its owner")
}
