package events_test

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
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// createdFor returns every ContactCreated for the address in queue order.
func createdFor(t *testing.T, env *testhelper.TestEnv, email string) []*contactevents.ContactCreated {
	t.Helper()
	queued := testhelper.Queued[*contactevents.ContactCreated](t, env, systemevent.ContactCreated)
	var matching []*contactevents.ContactCreated
	for _, ev := range queued {
		if ev.Email == email {
			matching = append(matching, ev)
		}
	}
	return matching
}

// An error from the transaction body rolls back the state write AND the event.
func TestWithinTxRollsBackOnError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	boom := errors.New("producer failed")

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		// test writes: transaction commit and rollback through the bus is the subject
		testhelper.UnscopedOf(tx).Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID("rolled-back@example.com").SetAction("x").ExecX(ctx)
		require.NoError(t, pub.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "rolled-back@example.com"}))
		return boom
	})
	require.ErrorIs(t, err, boom)

	exists, err := env.Unscoped.Event.Query().Where(event.SubjectID("rolled-back@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists, "the state write is rolled back")
	matchingCreated := createdFor(t, env, "rolled-back@example.com")
	assert.Empty(t, matchingCreated, "and so is the event")
}

// An update ent runs in a transaction of its own joins the bus's: it commits with the event
// when the body succeeds and rolls back with it when the body fails.
func TestWithinTxOwnsTheCommitOfAnUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	rename := func(name, email string, result error) error {
		return env.Bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
			// test writes: an update committing or rolling back with the bus transaction is the subject
			testhelper.UnscopedOf(tx).Contact.UpdateOneID(fixtures.ContactAliceID).SetFirstName(name).ExecX(ctx)
			require.NoError(t, pub.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email}))
			return result
		})
	}

	require.NoError(t, rename("Committed", "committed@example.com", nil))
	boom := errors.New("producer failed")
	require.ErrorIs(t, rename("Discarded", "discarded@example.com", boom), boom)

	assert.Equal(t, "Committed", *env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID).FirstName)
	committedCreated := createdFor(t, env, "committed@example.com")
	assert.Equal(t, []*contactevents.ContactCreated{{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "committed@example.com"}}, committedCreated, "the event commits with the update")
	matchingCreated := createdFor(t, env, "discarded@example.com")
	assert.Empty(t, matchingCreated)
}

// A panic in the body rolls the transaction back and propagates to the caller.
func TestWithinTxRollsBackAndRepanics(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	assert.PanicsWithValue(t, "kaboom", func() {
		err := env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
			require.NoError(t, pub.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "panicked@example.com"}))
			panic("kaboom")
		})
		require.NoError(t, err) // not reached: the callback panics, and WithinTx rolls back and repanics
	})
	matchingCreated := createdFor(t, env, "panicked@example.com")
	assert.Empty(t, matchingCreated)
}

// preCommit counts its runs and fails with err.
type preCommit struct {
	runs int
	err  error
}

func (w *preCommit) Run(context.Context) error {
	w.runs++
	return w.err
}

// Work that fails before the commit rolls the bus's transaction back, and WithinTx returns its
// error.
func TestWithinTxRollsBackWhenWorkBeforeCommitFails(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	boom := errors.New("work failed")

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the rollback of this write is the subject
		testhelper.UnscopedOf(tx).Event.Create().SetWorkspaceID(fixtures.AcmeID).SetSubjectID("before-commit@example.com").SetAction("x").ExecX(ctx)
		u, ok := tx.Underlying()
		require.True(t, ok)
		u.(*db.Tx).BeforeCommit("key", func() db.PreCommit { return &preCommit{err: boom} })
		return nil
	})

	require.ErrorIs(t, err, boom)
	exists, err := env.Unscoped.Event.Query().Where(event.SubjectID("before-commit@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}
