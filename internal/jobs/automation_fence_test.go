package jobs_test

import (
	"context"
	"sync"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// noFence is the Fencer of the ordinary tests, whose database is one transaction on one
// connection: no second writer exists there, and a lock held on that connection would starve
// the effect's own queries. The tests below use a database with real connections.
func noFence(ctx context.Context, _ *ent.Scoped, _ int64, effect automations.Effect) error {
	return effect(ctx, nil)
}

// settled reports whether ch is closed, without waiting.
func settled(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// sendGate is what a blocking sender tells and is told: started closes when the first send is in
// flight, release lets it go on, and done closes once the send has been recorded.
type sendGate struct {
	started chan struct{}
	release func()
	done    chan struct{}
}

// newBlockingSender holds the send in flight until the gate's release, and records it in its mailbox.
func newBlockingSender() (*mailbox, *sendGate) {
	gateOpen := make(chan struct{})
	gate := &sendGate{started: make(chan struct{}), release: sync.OnceFunc(func() { close(gateOpen) }), done: make(chan struct{})}
	sender := newMailbox()
	record := sender.sender.SendFunc
	sender.sender.SendFunc = func(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
		close(gate.started)
		<-gateOpen
		receipt, err := record(ctx, msg)
		close(gate.done)
		return receipt, err
	}
	return sender, gate
}

// realEnv is the step executor of a committed env, so an exit and a step are two writers that
// really contend for the Enrollment's row.
type realEnv struct {
	env    *testhelper.TestEnv
	client *ent.Client
	scoped *ent.Scoped
	fence  automations.Fencer
}

func newRealEnv(t *testing.T) *realEnv {
	t.Helper()
	env := testhelper.Setup(t, testhelper.Committed())
	return &realEnv{env: env, client: env.DB, scoped: env.DB.Scoped(fixtures.AcmeID), fence: automations.FenceOn(env.Unscoped)}
}

// bus is the env's bus.
func (e *realEnv) bus(*testing.T) *events.Bus { return e.env.Bus }

// queueThrough wraps the queue of the env's bus with wrap, which sees every job the bus's
// transactions insert from then on.
func (e *realEnv) queueThrough(t *testing.T, wrap func(events.JobQueue) events.JobQueue) {
	t.Helper()
	queue, err := jobs.NewInserter(e.env.SQLDB)
	require.NoError(t, err)
	e.env.Bus.UseJobs(wrap(queue))
}

// stepper is the Step execution over a provider that sends through sender.
func (e *realEnv) stepper(t *testing.T, sender messaging.EmailSender) *automations.StepExecution {
	t.Helper()
	bus := e.bus(t)
	mod := outboundmessages.New(
		outboundmessages.NewRouting(resolvingTo(sender), nil, nil, testhelper.Module[*integrations.Module](e.env), testhelper.Module[*sendingdomains.Module](e.env), testhelper.Module[*integrations.Standing](e.env)),
		outboundmessages.NewLinks(messagetoken.New(e.env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](e.env), testhelper.Module[*integrations.StartLinks](e.env)),
		outboundmessages.NewClaims(bus, testhelper.Module[*frequencycap.Module](e.env), testhelper.Module[*providerlimit.Module](e.env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](e.env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](e.env), time.Now),
		outboundmessages.NewWorkspacePolicy(holds.New(nil, nil, nil, func() bool { return true }, time.Now), testhelper.Module[*workspaces.Module](e.env), false, false),
	)
	return automations.NewStepExecution(bus, mod, automations.NewStepEffects(testhelper.Module[*contacts.Module](e.env), testhelper.Module[*notifies.Module](e.env), nil), e.fence, time.Now)
}

// enrollments is the env's Step execution, for a race that hands it an Event: it ends and makes
// Enrollments in transactions of the env's bus.
func (e *realEnv) enrollments() *automations.StepExecution {
	return testhelper.Module[*automations.StepExecution](e.env)
}

// runRowIsLocked reports whether another writer would have to wait for the Enrollment's row:
// the lock an exit's update needs is refused at once (NOWAIT) instead of queued.
func (e *realEnv) runRowIsLocked(t *testing.T, runID int64) bool {
	t.Helper()
	ctx := t.Context()
	tx, err := e.client.Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = testhelper.UnscopedOf(tx.Client()).AutomationRun.Query().Where(automationrun.ID(runID)).
		ForUpdate(entsql.WithLockAction(entsql.NoWait)).IDs(ctx)
	return err != nil
}

// exitResult is how an exit ended and whether the send had already finished by then.
type exitResult struct {
	err          error
	afterTheSend bool
	ended        bool
}

// An exit that arrives while a step's mail is in flight waits for the mail: the send is
// linearized before the exit, so exactly one mail goes out for the step and none after it.
func TestExitDuringAnEmailStepWaitsForTheSendAndNothingFollows(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	sender, bs := newBlockingSender()
	t.Cleanup(bs.release) // a failed assertion must not leave the send blocked
	stepper := e.stepper(t, sender.sender)
	runID := int64(fixtures.AutomationRunFenceWelcomeAliceID)

	first := e.env.StepIDAt(t, runID, 0)
	stepDone := make(chan error, 1)
	go func() {
		// test writes: the email step running under the Enrollment's lock is the in-flight send the exit must wait for: the test asserts exactly one mail goes out
		stepDone <- stepper.Step(ctx, e.scoped, runID, first)
	}()
	testhelper.Receive(t, bs.started, "the send starts")
	locked := e.runRowIsLocked(t, runID)
	require.True(t, locked, "an in-flight send holds the Enrollment")

	exited := make(chan exitResult, 1)
	go func() {
		// test writes: the exit arriving while the mail is in flight is the operation under test: it must wait for the send, then end the Enrollment
		ended, err := e.env.ExitEnrollment(ctx, e.scoped, fixtures.AutomationWelcomeSeriesID, fixtures.ContactAliceID)
		exited <- exitResult{err: err, afterTheSend: settled(bs.done), ended: ended}
	}()
	bs.release()

	stepErr := testhelper.Receive(t, stepDone, "the step finishes")
	require.NoError(t, stepErr)
	got := testhelper.Receive(t, exited, "the exit finishes")
	require.NoError(t, got.err)
	assert.True(t, got.afterTheSend, "the exit returned only after the send had finished")
	assert.True(t, got.ended)
	assert.Equal(t, runstate.ProgressStateExited, e.env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	recipients := sender.recipients()
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, recipients, "exactly one mail for the step")

	// test writes: the step executed again after the exit is the check: the test asserts it sends no second mail for an exited Enrollment
	require.NoError(t, stepper.Step(ctx, e.scoped, runID, first))
	recipients = sender.recipients()
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, recipients, "no later step sends")
}

// The same order holds for an HTTP step: the call is in flight under the Enrollment's lock.
func TestExitDuringAnHTTPStepWaitsForTheCall(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	cipher := e.env.Cipher
	queue := testhelper.RiverClientOn(t, e.env.SQLDB)
	workCtx := rivertest.WorkContext(ctx, queue)

	rcv := newHookReceiver(t)
	started, gate := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(gate) })
	t.Cleanup(release) // a failed assertion must not leave the receiver's handler blocked
	rcv.onCall = func() {
		close(started)
		<-gate
	}
	bus := e.bus(t)
	runID := int64(fixtures.AutomationRunFenceHttpWaitAliceID)
	w := jobs.NewRunHTTPStepWorker(testhelper.UnscopedOf(e.client), automations.NewHTTPStepExecution(automations.NewStepExecution(bus, nil, nil, e.fence, time.Now), cipher, rcv.routed(webhook.NewClientAllowing(2*time.Second, rcv.allow)), httpcall.NewReceivers(time.Now)), lowestDraw)

	call := e.env.StepIDAt(t, runID, 0)
	workDone := make(chan error, 1)
	go func() {
		workDone <- w.Work(workCtx, &river.Job[automations.RunHTTPStepArgs]{
			JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts, CreatedAt: time.Now()},
			Args:   automations.RunHTTPStepArgs{WorkspaceID: fixtures.AcmeID, RunID: runID, StepID: call},
		})
	}()
	testhelper.Receive(t, started, "the work starts")
	locked := e.runRowIsLocked(t, runID)
	require.True(t, locked, "an in-flight call holds the Enrollment")

	exited := make(chan error, 1)
	go func() {
		// test writes: the exit arriving while the HTTP call is in flight is the operation under test: it must wait for the call, which is made exactly once
		_, err := e.env.ExitEnrollment(ctx, e.scoped, fixtures.AutomationJobsHttpWaitID, fixtures.ContactAliceID)
		exited <- err
	}()
	release()

	workErr := testhelper.Receive(t, workDone, "the work finishes")
	require.NoError(t, workErr)
	exitErr := testhelper.Receive(t, exited, "the exit finishes")
	require.NoError(t, exitErr)
	assert.Equal(t, runstate.ProgressStateExited, e.env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	bodies := callBodies(rcv.received())
	assert.Equal(t, []string{`{"ok":true}`}, bodies, "exactly one call for the step")
}
