package sources_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// itemCase is one kind of item of a delivery: what a delivery of it sends and stores.
type itemCase struct {
	name      string
	body      string
	messageID string
	stored    func(context.Context, *scoped.Scoped) (bool, error)
	// cancelsAfterInsert ends the request inside the item's transaction.
	cancelsAfterInsert func(*testhelper.TestEnv, context.CancelFunc)
}

func actionStored(action string) func(context.Context, *scoped.Scoped) (bool, error) {
	return func(ctx context.Context, s *scoped.Scoped) (bool, error) {
		return s.Event().Query().Where(event.Action(action)).Exist(ctx)
	}
}

func cancelsAfterEvent(env *testhelper.TestEnv, cancel context.CancelFunc) {
	env.Unscoped.Event.Use(hook.On(cancelsAfter(cancel), ent.OpCreate))
}

var itemCases = []itemCase{
	{
		name:      "a Track",
		body:      `{"type":"track","event":"Commit Checked","userId":"user-1","messageId":"commit-track"}`,
		messageID: "commit-track", stored: actionStored("Commit Checked"), cancelsAfterInsert: cancelsAfterEvent,
	},
	{
		name:      "an anonymous Track",
		body:      `{"type":"track","event":"Commit Checked","anonymousId":"commit-visitor","messageId":"commit-anonymous"}`,
		messageID: "commit-anonymous", stored: actionStored("Commit Checked"), cancelsAfterInsert: cancelsAfterEvent,
	},
	{
		name:      "an Identify",
		body:      `{"type":"identify","userId":"commit-person","messageId":"commit-identify"}`,
		messageID: "commit-identify",
		stored: func(ctx context.Context, s *scoped.Scoped) (bool, error) {
			return s.Contact().Query().Where(contact.SubjectID("commit-person")).Exist(ctx)
		},
		cancelsAfterInsert: func(env *testhelper.TestEnv, cancel context.CancelFunc) {
			env.Unscoped.EventSourceIdentify.Use(hook.On(cancelsAfter(cancel), ent.OpCreate))
		},
	},
}

// cancelDuringCommit delivers d and ends its request while the COMMIT of an item runs, and returns
// once the delivery has.
func cancelDuringCommit(t *testing.T, env *testhelper.TestEnv, release func(), d delivery) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		deliverUnder(ctx, env, d)
	}()
	require.Eventually(t, func() bool {
		waiting, err := testhelper.LockWaiters(t.Context(), env.SQLDB)
		return err == nil && waiting > 0
	}, 10*time.Second, 10*time.Millisecond, "the COMMIT was not held")

	cancel()

	// A delivery that waits for its COMMIT cannot return while the lock is held, however long this
	// waits: the time only bounds how soon one that gives up is caught.
	select {
	case <-done:
		t.Error("the delivery did not wait for its COMMIT")
	case <-time.After(time.Second):
	}
	release()
	<-done
}

func outcomesOf(t *testing.T, env *testhelper.TestEnv, messageID string) []string {
	t.Helper()
	rows, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().
		Where(trackingattempt.ClientEventID(messageID)).Order(ent.Asc(trackingattempt.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(a *ent.TrackingAttempt, _ int) string { return a.Outcome })
}

func isStored(t *testing.T, env *testhelper.TestEnv, w itemCase) bool {
	t.Helper()
	stored, err := w.stored(t.Context(), scoped.New(env.DB, fixtures.StarkID))
	require.NoError(t, err)
	return stored
}

func TestARequestThatEndsDuringTheCommitOfAnItemLeavesItStoredAndAccepted(t *testing.T) {
	for _, w := range itemCases {
		t.Run(w.name, func(t *testing.T) {
			env := setup(t, testhelper.Committed())
			release := env.HoldCommits(t)

			cancelDuringCommit(t, env, release, delivery{path: segmentPath, key: segmentKey, body: w.body})

			stored := isStored(t, env, w)
			outcomes := outcomesOf(t, env, w.messageID)
			assert.True(t, stored)
			assert.Equal(t, []string{"accepted"}, outcomes)
		})
	}
}

// request sequence: the repeat of the rolled back delivery takes the same locks and unique keys.
func TestARequestThatEndsBeforeTheCommitOfAnItemStoresNothingAndHoldsNoLock(t *testing.T) {
	for _, w := range itemCases {
		t.Run(w.name, func(t *testing.T) {
			env := setup(t, testhelper.Committed())
			d := delivery{path: segmentPath, key: segmentKey, body: w.body}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			w.cancelsAfterInsert(env, cancel)

			rec := deliverUnder(ctx, env, d)

			notProcessed(t, rec)
			require.ErrorIs(t, ctx.Err(), context.Canceled)
			stored := isStored(t, env, w)
			outcomes := outcomesOf(t, env, w.messageID)
			require.False(t, stored)
			require.Equal(t, []string{"rejected"}, outcomes)

			// The repeat takes the same locks and unique keys as the one rolled back.
			deliverOK(t, env, d)
			repeated := isStored(t, env, w)
			assert.True(t, repeated)
		})
	}
}

func TestTheItemsAfterOneWhoseRequestEndedAreNotStored(t *testing.T) {
	env := setup(t, testhelper.Committed())
	release := env.HoldCommits(t)

	cancelDuringCommit(t, env, release, delivery{path: segmentPath, key: segmentKey, body: `{"batch":[
		{"type":"track","event":"Commit Checked","userId":"user-1","messageId":"commit-first"},
		{"type":"track","event":"Next Checked","userId":"user-1","messageId":"commit-next"}]}`})

	first, err := actionStored("Commit Checked")(t.Context(), scoped.New(env.DB, fixtures.StarkID))
	require.NoError(t, err)
	next, err := actionStored("Next Checked")(t.Context(), scoped.New(env.DB, fixtures.StarkID))
	require.NoError(t, err)
	assert.True(t, first)
	assert.False(t, next)
	firstOutcomes := outcomesOf(t, env, "commit-first")
	nextOutcomes := outcomesOf(t, env, "commit-next")
	assert.Equal(t, []string{"accepted"}, firstOutcomes)
	assert.Empty(t, nextOutcomes)
}

// notProcessed asserts the answer that asks the sender to send again (batch.ErrNotProcessed).
func notProcessed(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"not_processed"`)
}

func TestADeliveryWithOnlyTheTimeToAnswerBeginsNoItem(t *testing.T) {
	env := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), batch.Reserve)
	defer cancel()

	rec := deliverUnder(ctx, env, settledTrack)

	notProcessed(t, rec)
	recorded := recordedLicenseCheck(t, env)
	attempts := settledAttempts(t, env)
	require.False(t, recorded)
	assert.Empty(t, attempts)
}
