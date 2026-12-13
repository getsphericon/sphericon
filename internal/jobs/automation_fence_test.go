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
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/httpspec"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// noFence is the Fencer of the ordinary tests, whose database is one transaction on one
// connection: no second writer exists there, and a lock held on that connection would starve
// the effect's own queries. The tests below use a database with real connections.
func noFence(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
	return effect(ctx)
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

// blockingSender holds every send in flight until released, and tells when it is.
type blockingSender struct {
	fakeSender

	started chan struct{}
	gate    chan struct{}
	release func()
	done    chan struct{}
}

func newBlockingSender() *blockingSender {
	gate := make(chan struct{})
	return &blockingSender{
		started: make(chan struct{}), gate: gate, release: sync.OnceFunc(func() { close(gate) }), done: make(chan struct{}),
	}
}

func (b *blockingSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	close(b.started)
	<-b.gate
	receipt, err := b.fakeSender.Send(ctx, msg)
	close(b.done)
	return receipt, err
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
	mod := outboundmessages.New(bus, holds.New(nil, func() bool { return true }, 0, time.Now), resolvingTo(sender), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](e.env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
	return automations.NewStepExecution(bus, mod, testhelper.Module[*contacts.Module](e.env), e.fence, nil, nil, time.Now)
}

// enrollments is the env's Step execution, for a race that hands it an Event: it ends and makes
// Enrollments in transactions of the env's bus.
func (e *realEnv) enrollments() *automations.StepExecution {
	return testhelper.Module[*automations.StepExecution](e.env)
}

// enrolledNow enrolls the Contact in the Automation as a Rule whose Event is no longer stored does
// (the Enrollment begins now and no Event began it), and returns the Enrollment.
func (e *realEnv) enrolledNow(t *testing.T, automationID, contactID int64) int64 {
	t.Helper()
	ctx := t.Context()
	in := automations.EnrollOnRuleInput{AutomationID: automationID, ContactID: contactID}
	// test writes: the Rule-style entry makes the Enrollment the fence tests then race an exit against: its writes are what the exit must be linearized after
	made, err := e.enrollments().EnrollOnRule(ctx, e.scoped, in)
	require.NoError(t, err)
	require.True(t, made.Enrolled)
	run, err := e.env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		Only(ctx)
	require.NoError(t, err)
	return run.ID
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
	bs := newBlockingSender()
	t.Cleanup(bs.release) // a failed assertion must not leave the send blocked
	stepper := e.stepper(t, bs)
	runID := e.enrolledNow(t, fixtures.AutomationWelcomeSeriesID, fixtures.ContactAliceID)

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
	assert.Equal(t, automationrun.ProgressStateExited, e.env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	recipients := bs.recipients()
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, recipients, "exactly one mail for the step")

	// test writes: the step executed again after the exit is the check: the test asserts it sends no second mail for an exited Enrollment
	require.NoError(t, stepper.Step(ctx, e.scoped, runID, first))
	recipients = bs.recipients()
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
	slack := testhelper.LatestSteps(ctx, t, e.env.Unscoped, fixtures.AutomationNotifySlackID)
	// A wait after the call keeps the Enrollment active once the call moves it on, for the exit.
	steps := automationstep.Root(automationstep.Step{ID: slack.Steps[0].ID, Payload: automationstep.HTTP{
		Name: "notify",
		URL:  rcv.srv.URL, Body: `{"ok":true}`, Headers: []httpspec.Header{{Name: "Authorization"}},
	}}, automationstep.New(automationstep.Wait{Seconds: 3600}))
	bus := e.bus(t)
	mod := testhelper.Module[*automations.Module](e.env)
	_, err := mod.Update(ctx, e.scoped, fixtures.AutomationNotifySlackID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, e.scoped, fixtures.AutomationNotifySlackID)), Steps: &steps})
	require.NoError(t, err)
	// The edit is a draft until it is published (ADR 0065); the Enrollment begins on the live one.
	// test writes: the HTTP step must call the receiver the test starts, whose URL exists only at run time, so the draft edit and its publication cannot be a fixture
	_, err = mod.Publish(ctx, e.scoped, fixtures.AutomationNotifySlackID, testhelper.AutomationRevisionIn(ctx, t, e.scoped, fixtures.AutomationNotifySlackID))
	require.NoError(t, err)
	runID := e.enrolledNow(t, fixtures.AutomationNotifySlackID, fixtures.ContactAliceID)
	w := jobs.NewRunHTTPStepWorker(testhelper.UnscopedOf(e.client), automations.NewStepExecution(bus, nil, testhelper.Module[*contacts.Module](e.env), e.fence, cipher, webhook.NewClientAllowing(2*time.Second, rcv.allow), time.Now), lowestDraw)

	call := e.env.StepIDAt(t, runID, 0)
	workDone := make(chan error, 1)
	go func() {
		workDone <- w.Work(workCtx, &river.Job[automations.RunHTTPStepArgs]{
			JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: automations.RunHTTPStepArgs{}.InsertOpts().MaxAttempts, CreatedAt: time.Now()},
			Args:   automations.RunHTTPStepArgs{RunID: runID, StepID: call},
		})
	}()
	testhelper.Receive(t, started, "the work starts")
	locked := e.runRowIsLocked(t, runID)
	require.True(t, locked, "an in-flight call holds the Enrollment")

	exited := make(chan error, 1)
	go func() {
		// test writes: the exit arriving while the HTTP call is in flight is the operation under test: it must wait for the call, which is made exactly once
		_, err := e.env.ExitEnrollment(ctx, e.scoped, fixtures.AutomationNotifySlackID, fixtures.ContactAliceID)
		exited <- err
	}()
	release()

	workErr := testhelper.Receive(t, workDone, "the work finishes")
	require.NoError(t, workErr)
	exitErr := testhelper.Receive(t, exited, "the exit finishes")
	require.NoError(t, exitErr)
	assert.Equal(t, automationrun.ProgressStateExited, e.env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	bodies := callBodies(rcv.received())
	assert.Equal(t, []string{`{"ok":true}`}, bodies, "exactly one call for the step")
}
