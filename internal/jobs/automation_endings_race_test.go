package jobs_test

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// holdingQueue holds the transaction that queues the first job open, once the work before the
// queueing is done, until it is released: for an Enrollment, once it is written and has looked for
// the exit and goal Events, and before it commits. The jobs after the first pass on, so the other
// writers of the bus run while it holds.
type holdingQueue struct {
	events.JobQueue

	first   atomic.Bool
	reached chan struct{}
	gate    chan struct{}
	arrive  func()
	release func()
}

func newHoldingQueue() *holdingQueue {
	reached, gate := make(chan struct{}), make(chan struct{})
	return &holdingQueue{
		reached: reached, gate: gate,
		arrive: sync.OnceFunc(func() { close(reached) }), release: sync.OnceFunc(func() { close(gate) }),
	}
}

func (q *holdingQueue) InsertTx(ctx context.Context, tx *sql.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	if q.first.CompareAndSwap(false, true) {
		q.arrive()
		<-q.gate
	}
	return q.JobQueue.InsertTx(ctx, tx, args, opts)
}

// The goal Event is stored and handled while the trigger's Enrollment is written but not yet
// committed: the Enrollment looked for the payment before it was stored, and the payment's
// evaluation cannot see an uncommitted Enrollment. Both take the Contact's lock, so the payment's
// evaluation waits for the Enrollment to commit and then ends it: it reaches its goal and its
// first step sends nothing (#751).
func TestAGoalEventHandledWhileTheEnrollmentCommitsEndsIt(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	failed := time.Now().Add(-time.Minute)
	paid := failed.Add(30 * time.Second)
	// test writes: publish the occurrence before the queue holds the Enrollment write.
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, e.env, fixtures.AcmeID, automations.OnEventInput{ContactID: fixtures.ContactAliceID, Event: automations.Event{Action: "payment_failed", OccurredAt: failed}})
	hold := newHoldingQueue()
	t.Cleanup(hold.release) // a failed assertion must not leave the enrollment blocked
	e.queueThrough(t, func(q events.JobQueue) events.JobQueue {
		hold.JobQueue = q
		return hold
	})
	probe := e.env.SQLDB

	enrolled := make(chan error, 1)
	go func() {
		// test writes: the payment_failed trigger is the Enrollment write held uncommitted while the goal Event is handled: the test asserts the goal still ends it
		enrolled <- e.enrollments().OnEvent(ctx, e.scoped, occurrence)
	}()
	testhelper.Receive(t, hold.reached, "the held write is reached")
	goal := testhelper.PublishedAutomationOccurrence(ctx, t, e.env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID,
		Event:     automations.Event{Action: "payment_succeeded", OccurredAt: paid},
	})
	ended, endDone := make(chan error, 1), make(chan struct{})
	go func() {
		// test writes: the payment_succeeded goal Event is raced against the uncommitted Enrollment: the test asserts it waits for the Contact's lock and then ends the Enrollment
		ended <- e.enrollments().OnEvent(ctx, e.scoped, goal)
		close(endDone)
	}()
	require.Eventually(t, func() bool {
		waiting, err := testhelper.LockWaiters(ctx, probe)
		return settled(endDone) || (err == nil && waiting > 0)
	}, 10*time.Second, 5*time.Millisecond, "the payment's evaluation finished or waits for the Enrollment")
	hold.release()
	enrollErr := testhelper.Receive(t, enrolled, "the enrollment finishes")
	require.NoError(t, enrollErr)
	endErr := testhelper.Receive(t, ended, "the ending finishes")
	require.NoError(t, endErr)

	run, err := e.env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationPaymentRecoveryID), automationrun.ContactID(fixtures.ContactAliceID)).
		Only(ctx)
	require.NoError(t, err)
	fs := newMailbox()
	stepper := e.stepper(t, fs.sender)
	firstStep := e.env.StepIDAt(t, run.ID, 0)
	// test writes: the first step runs after the goal ended the Enrollment: the test asserts it sends nothing
	require.NoError(t, stepper.Step(ctx, e.scoped, run.ID, firstStep))
	after, err := e.env.Unscoped.AutomationRun.Get(ctx, run.ID)
	require.NoError(t, err)

	assert.Equal(t, runstate.ProgressStateGoalReached, after.ProgressState)
	assert.Empty(t, fs.sent(), "the first step sends no recovery mail to a payer")
}
