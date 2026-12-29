package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// passingClock is a clock that has passed a year more every time it is read: whatever time a
// wait recorded, the queue's run of its follow-up finds that time gone by. A test that drives an
// Automation to its end lets waits pass this way.
func passingClock() func() time.Time {
	now := time.Now()
	return func() time.Time {
		now = now.Add(365 * 24 * time.Hour)
		return now
	}
}

// stepperOf is the Step execution over the sender resolver, its clock passing every wait.
func stepperOf(env *testhelper.TestEnv, resolver outboundmessages.Senders) *automations.StepExecution {
	return stepperAt(env, newMod(env, resolver), passingClock())
}

// stepperWith is the Step execution over mod, on the wall clock.
func stepperWith(env *testhelper.TestEnv, mod *outboundmessages.Module) *automations.StepExecution {
	return stepperAt(env, mod, time.Now)
}

// stepperAt is the Step execution over mod, on the clock now.
func stepperAt(env *testhelper.TestEnv, mod *outboundmessages.Module, now func() time.Time) *automations.StepExecution {
	return automations.NewStepExecution(env.Bus, mod, automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil), noFence, now)
}

// queueStep queues the step job of an Enrollment standing on a fixture, as the enroll or the
// previous step would have, but on the default queue whatever the Step is.
func queueStep(t *testing.T, env *testhelper.TestEnv, runID int64) {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	env.EnqueueJob(t, automations.RunStepArgs{WorkspaceID: run.WorkspaceID, RunID: runID, StepID: lo.FromPtr(run.CurrentStepID)})
}

// topUpSteps gives the Enrollments due in the backlog the jobs their accounts have places for, as the
// periodic job does.
func topUpSteps(t *testing.T, env *testhelper.TestEnv, steps *automations.StepExecution) {
	t.Helper()
	// test writes: the top-up is the operation under test: every caller asserts what it queues or what that sends
	require.NoError(t, steps.TopUp(t.Context(), env.Unscoped))
}

// stepOnce executes the step an Enrollment of Acme stands on, and returns what the step returned.
func stepOnce(t *testing.T, env *testhelper.TestEnv, mod *automations.StepExecution, runID int64) error {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	// test writes: the step execution is the engine step under test in every caller: each reads the Enrollment, the Step record and the queue the step leaves
	return mod.Step(t.Context(), env.DB.Scoped(run.WorkspaceID), runID, env.CurrentStepID(t, runID))
}

// queuedSteps are the args of the step jobs waiting in the queue.
func queuedSteps(t *testing.T, env *testhelper.TestEnv) []map[string]any {
	t.Helper()
	return env.JobsOf(t, automations.RunStepArgs{}.Kind())
}

// stepJob is the args of a queued step job of the Enrollment runID as JobsOf reads them, its
// Workspace included: the job of the Step at pos of the Enrollment's version ("" past the last).
func stepJob(t *testing.T, env *testhelper.TestEnv, runID int64, pos int) map[string]any {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	return map[string]any{"run_id": float64(runID), "step_id": env.StepIDAt(t, runID, pos).String(), jobkind.WorkspaceArg: float64(run.WorkspaceID)}
}

// stepAt is the args of the queued job of the Step the Enrollment runID stands on now.
func stepAt(t *testing.T, env *testhelper.TestEnv, runID int64) map[string]any {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	return map[string]any{"run_id": float64(runID), "step_id": lo.FromPtr(run.CurrentStepID).String(), jobkind.WorkspaceArg: float64(run.WorkspaceID)}
}

// stepRecordsOf is what the Enrollment runID of Acme kept of the Steps it reached, read through the
// Automations module, in the order it reached them.
func stepRecordsOf(t *testing.T, env *testhelper.TestEnv, runID int64) []*ent.AutomationStepRecord {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	read, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), env.DB.Scoped(run.WorkspaceID), runID)
	require.NoError(t, err)
	return read.Edges.StepRecords
}

// triggerOf is the event that enrolls a fixture Automation: its live version's Trigger, or its draft's
// when it was never published.
func triggerOf(t *testing.T, env *testhelper.TestEnv, automationID int64) string {
	t.Helper()
	ctx := t.Context()
	a := env.Unscoped.Automation.Query().Where(automation.ID(automationID)).WithLiveAndDraftVersions().OnlyX(ctx)
	version := a.LiveVersion()
	if version == nil {
		version = a.DraftVersion()
	}
	return version.TriggerAction
}

// enrollVia enrolls the Contact through the Automation's own trigger and returns its one run.
func enrollVia(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) int64 {
	t.Helper()
	trigger := triggerOf(t, env, automationID)
	// test writes: the Automation's own trigger Event is the entry the callers check, as the trigger job hands it: it begins the Enrollment whose due moment, Step records or queue they assert, or which they then step, so it is not a fixture row
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: trigger, OccurredAt: time.Now()},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID), occurrence))
	return enrollmentOf(t, env, automationID, contactID)
}

// enrollmentOf is the id of the Contact's one Enrollment in the Automation: the test fails, with
// msgAndArgs when given, unless the Contact has exactly one.
func enrollmentOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64, msgAndArgs ...any) int64 {
	t.Helper()
	id, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		OnlyID(t.Context())
	if len(msgAndArgs) == 0 {
		msgAndArgs = []any{"the Contact has one Enrollment in the Automation"}
	}
	require.NoError(t, err, msgAndArgs...)
	return id
}

// recordStepIDs is the Step of each Step record, in the order of the records.
func recordStepIDs(records []*ent.AutomationStepRecord) []automationstep.ID {
	return lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.ID { return r.StepID })
}

// emailSend is who a queued message.sent went to and the Automation that sent it.
type emailSend struct {
	To           string
	AutomationID int64
}

// emailSends are the queued message.sent Events, in the order they were published.
func emailSends(t *testing.T, env *testhelper.TestEnv) []emailSend {
	t.Helper()
	sent := testhelper.Queued[*sendingevents.MessageOutcome](t, env, systemevent.MessageSent)
	return lo.Map(sent, func(e *sendingevents.MessageOutcome, _ int) emailSend {
		return emailSend{To: e.Email, AutomationID: e.AutomationID}
	})
}

// enrollmentsOf is the ids of the Contact's Enrollments in the Automation.
func enrollmentsOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []int64 {
	t.Helper()
	return env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		IDsX(t.Context())
}

func TestAutomationEnrollAndRun(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	runID := enrollVia(t, env, fixtures.AutomationJobsGreetingID, alice.ID)

	// Enroll-once: a second matching event creates no new run.
	trigger := triggerOf(t, env, fixtures.AutomationJobsGreetingID)
	// test writes: a second matching Event is the operation under test: enroll-once means it must create no new run
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: alice.ID,
		Event:     automations.Event{Action: trigger, OccurredAt: time.Now()},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), occurrence))
	runIDs := enrollmentsOf(t, env, fixtures.AutomationJobsGreetingID, alice.ID)
	assert.Equal(t, []int64{runID}, runIDs)

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	// Two email steps fired (the wait step does not send).
	recipients := fs.recipients()
	require.Equal(t, []string{alice.Email.String(), alice.Email.String()}, recipients)
	assert.Equal(t, "Hi "+*alice.FirstName, fs.sent()[0].Subject)
	assert.NotContains(t, fs.sent()[0].HTML, "{{")

	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)

	// Each automation send publishes message.sent, so an
	// automation send is segmentable through the same Event log as broadcast sends.
	// Two email steps mean two send facts for this contact.
	sends := emailSends(t, env)
	greeting := emailSend{To: alice.Email.String(), AutomationID: fixtures.AutomationJobsGreetingID}
	assert.Equal(t, []emailSend{greeting, greeting}, sends)
}

// A per-source opt-out is scoped: unsubscribing from "broadcasts" does not block
// an automation (a different sending source). Bob is opted out of broadcasts only.
func TestAutomationUnaffectedByBroadcastUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSingleEmailBobID)
	queueStep(t, env, runID)

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	recipients := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactBobEmail}, recipients, "broadcasts opt-out must not block the automation")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
}

// An automation send carries an unsubscribe footer scoped to the automation, so
// the recipient can opt out of future email from the Automation.
func TestAutomationSendIncludesUnsubscribeFooter(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunJobsSingleEmailLiamID)

	fs := newMailbox()
	mod := emailOutbound(env, resolvingTo(fs.sender), messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now), outboundmessages.Config{}, time.Now)
	env.RunQueuedSteps(t, stepperWith(env, mod))

	recipients := fs.recipients()
	require.Equal(t, []string{fixtures.ContactLiamEmail}, recipients)
	assert.Contains(t, fs.sent()[0].HTML, "https://app.test/e/u/", "automation email carries an unsubscribe link")
	// RFC 8058 one-click header (ADR 0012), scoped to this automation source.
	assert.Contains(t, fs.sent()[0].ListUnsubscribeURL, "https://app.test/e/u/",
		"automation sets a one-click unsubscribe URL")
}

func TestAutomationInactiveDoesNotEnroll(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	trigger := triggerOf(t, env, fixtures.AutomationWinBackID)
	// test writes: the Event of the inactive Automation's trigger is the operation under test: it must enroll no one
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID,
		Event:     automations.Event{Action: trigger, OccurredAt: time.Now()},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), occurrence))
	runIDs := enrollmentsOf(t, env, fixtures.AutomationWinBackID, fixtures.ContactAliceID)
	assert.Empty(t, runIDs, "the win-back automation is a draft")
}

// An Enrollment that reaches a wait stands on the wait itself (ADR 0124): reaching it records its
// due moment, on the Enrollment and in the wait's Step record, and queues the wait's own job for
// then, and nothing else.
func TestAnEnrollmentReachingAWaitStandsOnItUntilItIsDue(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := time.Now()
	runID := enrollVia(t, env, fixtures.AutomationJobsWaitFirstID, fixtures.ContactAliceID)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())

	require.NotNil(t, run.ResumeAt)
	waitID := env.StepIDAt(t, runID, 0)
	assert.Equal(t, waitID, lo.FromPtr(run.CurrentStepID), "the Enrollment stands on the wait")
	assert.WithinDuration(t, before.Add(time.Hour), *run.ResumeAt, time.Minute, "due an hour after it reached the wait")
	waitJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{waitJob}, queued, "the wait's own job is queued, and nothing else")
	assert.WithinDuration(t, *run.ResumeAt, schedules[0], time.Second, "for the due moment")
	require.Equal(t, []automationstep.ID{waitID}, recordStepIDs(records))
	assert.Equal(t, run.ResumeAt, records[0].DueAt, "the wait's Step record keeps its due moment")
	assert.Nil(t, records[0].LeftAt, "the Enrollment has not left the wait")
}

// The Instance times a wait on the Instance clock, not the wall: a year ahead of the wall, the
// Enrollment's one-hour wait is due an hour after that clock's time.
func TestTheInstanceTimesAWaitOnTheInstanceClock(t *testing.T) {
	at := time.Now().AddDate(1, 0, 0)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	runID := enrollVia(t, env, fixtures.AutomationJobsWaitFirstID, fixtures.ContactAliceID)
	want := at.Add(time.Hour)

	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)

	require.NotNil(t, run.ResumeAt)
	assert.WithinDuration(t, want, *run.ResumeAt, time.Microsecond, "an hour after the Instance clock's time")
}

// A wait's job that runs before the due moment (a restart, a job delivered early) queues itself
// for that moment and does nothing else: the Enrollment stays on the wait, due when it was, and
// the email after the wait is not sent early. At the due moment it moves on.
func TestAWaitRunBeforeItIsDueNeitherMovesEarlyNorWaitsTwice(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunTcWaitFirstTomID)
	queueStep(t, env, runID)
	due := env.Unscoped.AutomationRun.GetX(ctx, runID).ResumeAt
	fs := newMailbox()

	stepped := env.RunNextStep(t, stepperWith(env, newMod(env, resolvingTo(fs.sender))))
	require.True(t, stepped)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	assert.Empty(t, fs.sent(), "the email after the wait is not sent before the due moment")
	waitID := env.StepIDAt(t, runID, 0)
	assert.Equal(t, waitID, lo.FromPtr(run.CurrentStepID), "the Enrollment stays on the wait")
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	assert.Equal(t, due, run.ResumeAt, "the due moment is not computed again")
	waitJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{waitJob}, queued, "the wait's job waits for its moment")
	schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
	assert.WithinDuration(t, *due, schedules[0], time.Second)
	require.Equal(t, []automationstep.ID{waitID}, recordStepIDs(records))
	assert.Equal(t, due, records[0].DueAt)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	recipients := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactTrackConsentTomEmail}, recipients, "past the due moment the Enrollment moves on and sends")
}

// Every Step an Enrollment passes leaves a Step record of when it reached and left it (ADR 0124),
// and leaving the last Step completes the Enrollment in the same move: it stays on that Step and
// no further job is queued.
func TestEachStepAnEnrollmentPassesHasAStepRecordAndTheLastCompletesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsGreetingStepsAliceID)
	queueStep(t, env, runID)
	mod := stepperOf(env, resolvingTo(acceptingSender()))

	stepped := env.RunNextStep(t, mod) // the first email
	require.True(t, stepped)
	stepped = env.RunNextStep(t, mod) // the wait
	require.True(t, stepped)
	stepped = env.RunNextStep(t, mod) // the last email
	require.True(t, stepped)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "leaving the last Step completed the Enrollment")
	steps := []automationstep.ID{env.StepIDAt(t, runID, 0), env.StepIDAt(t, runID, 1), env.StepIDAt(t, runID, 2)}
	assert.Equal(t, steps[2], lo.FromPtr(run.CurrentStepID), "it ended on its last Step")
	queued := queuedSteps(t, env)
	assert.Empty(t, queued, "nothing is queued after the last Step")
	assert.Equal(t, steps, recordStepIDs(records))
	assert.Equal(t, []bool{true, true, true}, lo.Map(records, func(r *ent.AutomationStepRecord, _ int) bool { return r.LeftAt != nil }), "each Step was left")
	assert.Equal(t, []automationstep.Outcome{automationstep.OutcomeDone, automationstep.OutcomeDone, automationstep.OutcomeDone},
		lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.Outcome { return lo.FromPtr(r.Outcome) }))
	assert.Equal(t, []bool{false, true, false}, lo.Map(records, func(r *ent.AutomationStepRecord, _ int) bool { return r.DueAt != nil }), "only the wait has a due moment")
	assert.False(t, records[1].ReachedAt.Before(*records[0].LeftAt), "the wait was reached when the first email was left")
}

// An Enrollment on a version of no Steps has nothing to run: it completes as it begins, and no job
// is queued for it.
func TestAnEnrollmentOnAVersionOfNoStepsCompletesAsItBegins(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	auto := int64(fixtures.AutomationJeDatedEmptyID)
	trigger := triggerOf(t, env, auto)

	// test writes: Cleo's entry is the operation under test: an Enrollment begun on a live version of no Steps completes as it begins.
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.JeDatedID), testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.JeDatedID, automations.OnEventInput{
		ContactID: fixtures.ContactJeDatedCleoID, Event: automations.Event{Action: trigger, OccurredAt: time.Now()},
	}))
	require.NoError(t, err)
	runID := enrollmentOf(t, env, auto, fixtures.ContactJeDatedCleoID)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	assert.Nil(t, run.CurrentStepID, "it stands on no Step")
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

// A step job delivered again after its transaction committed (the queue completes a job in a
// separate step) finds the Enrollment on the next step: it does nothing and queues nothing.
func TestAStepJobExecutedTwiceMovesTheEnrollmentOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunTcWaitFirstTomID)
	mod := stepperOf(env, resolvingTo(acceptingSender()))
	tc := env.DB.Scoped(fixtures.TrackConsentAutomationID)

	waitID := env.StepIDAt(t, runID, 0)
	// test writes: the first execution of the wait step moves the Enrollment on: the test asserts the repeat after it does nothing and queues nothing
	require.NoError(t, mod.Step(ctx, tc, runID, waitID))
	afterFirst := queuedSteps(t, env)
	runAfterFirst := env.Unscoped.AutomationRun.GetX(ctx, runID)

	// test writes: the repeated execution of the same job is the operation under test: it must find the Enrollment on the next step and do nothing
	require.NoError(t, mod.Step(ctx, tc, runID, waitID))

	afterSecond := queuedSteps(t, env)
	assert.Equal(t, afterFirst, afterSecond, "the second execution queues nothing")
	runAfterSecond := env.Unscoped.AutomationRun.GetX(ctx, runID)
	emailID := env.StepIDAt(t, runID, 1)
	assert.Equal(t, emailID, lo.FromPtr(runAfterSecond.CurrentStepID), "the Enrollment moved once")
	assert.Equal(t, runAfterFirst.UpdatedAt, runAfterSecond.UpdatedAt, "the second execution wrote nothing")
	assert.Equal(t, runAfterFirst.ResumeAt, runAfterSecond.ResumeAt)
}

// A tag step delivered twice tags once and moves once: it is its version's last Step, so the
// first execution completes the Enrollment and neither queues a follow-up.
func TestATagStepJobExecutedTwiceMovesOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSystemTagAliceID)
	queueStep(t, env, runID)
	mod := stepperOf(env, resolvingTo(acceptingSender()))
	acme := env.DB.Scoped(fixtures.AcmeID)

	tagID := env.StepIDAt(t, runID, 0)
	// test writes: the first execution of the tag step tags and completes the Enrollment: the test asserts the repeat tags nothing again
	require.NoError(t, mod.Step(ctx, acme, runID, tagID))
	// test writes: the repeated execution of the tag step is the operation under test: it must tag once and move once
	require.NoError(t, mod.Step(ctx, acme, runID, tagID))

	tagJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{tagJob}, queued, "the enrolling job and no follow-up")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	current := env.CurrentStepID(t, runID)
	assert.Equal(t, tagID, current)
}

// A Contact erased after its step was queued takes the Enrollment with it: the step finds
// nothing, ends quietly and sends nothing. The job here names a run no row holds, the state the
// Erasure leaves.
func TestAStepOfAnEnrollmentErasedWithItsContactEndsQuietly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(424242)
	stepID := env.CurrentStepID(t, fixtures.AutomationRunJobsSingleEmailLiamID)
	fs := newMailbox()

	// test writes: the step of the Enrollment erased with its Contact is the operation under test: it must end quietly and send nothing
	require.NoError(t, stepperOf(env, resolvingTo(fs.sender)).Step(ctx, env.DB.Scoped(fixtures.AcmeID), runID, stepID))

	assert.False(t, env.Unscoped.AutomationRun.Query().Where(automationrun.ID(runID)).ExistX(ctx), "the Enrollment went with its Contact")
	assert.Empty(t, fs.sent())
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

// A hold on the source (here: a suspended Workspace) leaves the enrollment exactly
// where it was and queues the same step for later; the run is neither failed nor exited.
func TestAutomationHeldStepWaitsAndResumes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	runID := standingOn(t, env, fixtures.AutomationJeHeldHelloID, fixtures.ContactJeHeldHanaID)
	fs := newMailbox()
	mod := stepperOf(env, resolvingTo(fs.sender))

	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	heldID := env.StepIDAt(t, runID, 0)
	assert.Equal(t, heldID, lo.FromPtr(run.CurrentStepID), "a hold does not advance the enrollment")
	heldJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{heldJob}, queued, "the worker reschedules the same step")
	queues := stepQueues(t, env)
	assert.Equal(t, []string{automations.QueueSends}, queues, "among the sends")
	assert.Empty(t, fs.sent())

	// test writes: lifting the suspension of JeHeld is the operation under test: the held step sends once it is lifted.
	unsuspendWorkspace(t, env, fixtures.JeHeldID)
	env.RunQueuedSteps(t, mod)
	recipients := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactJeHeldHanaEmail}, recipients, "after the unfreeze the step sends")
}

// Naming no Integration is the Workspace default, the one every Automation used before.
func TestAnAutomationWithoutAnIntegrationSendsThroughTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunJobsGreetingStepsAliceID)

	var through []int64
	resolver := &SendersMock{EmailSenderFunc: func(_ context.Context, _ *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
		through = append(through, integ.ID)
		return acceptingSender(), nil
	}}
	env.RunQueuedSteps(t, stepperOf(env, resolver))

	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeDefaultID}, through)
}

// An Enrollment exited while a step is in flight stays exited: the late step's own
// outcome (here a send that can never be composed) finishes quietly instead of
// overwriting the exit.
func TestAutomationExitedMidStepStaysExitedAndTheLateStepFinishesQuietly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunJobsBrokenTemplateID)
	queueStep(t, env, run.ID)

	// The Contact unsubscribes while the step is already running: the provider lookup
	// is inside the step, after the run was read.
	resolver := &SendersMock{EmailSenderFunc: func(ctx context.Context, sc *ent.Scoped, _ *ent.Integration) (messaging.EmailSender, error) {
		// test writes: the exit while the step is in flight is the operation under test: the late step must leave the Enrollment exited
		_, err := env.ExitEnrollment(ctx, sc, run.AutomationID, run.ContactID)
		require.NoError(t, err)
		return acceptingSender(), nil
	}}

	env.RunQueuedSteps(t, stepperOf(env, resolver))

	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState)
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

func TestStepOnAnExitedRunSendsNothingAndStaysPut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := newMailbox()
	runID := int64(fixtures.AutomationRunJobsExitedOnEmailID)
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "nothing is sent after an exit")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	emailID := env.StepIDAt(t, runID, 0)
	assert.Equal(t, emailID, lo.FromPtr(run.CurrentStepID))
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

func TestTagStepOnAnExitedRunChangesNoTagAndDoesNotAdvance(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsExitedOnTagID)
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	assert.False(t, env.Unscoped.Contact.GetX(ctx, run.ContactID).QueryTags().Where(tag.Name("system-made")).ExistX(ctx), "the exited Contact was not tagged")
	tagID := env.StepIDAt(t, runID, 0)
	current := env.CurrentStepID(t, runID)
	assert.Equal(t, tagID, current)
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

func TestWaitStepOnAnExitedRunDoesNotSetResumeAt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsExitedOnWaitID) // exited with the wait step next
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	assert.Nil(t, run.ResumeAt)
	waitID := env.StepIDAt(t, runID, 1)
	assert.Equal(t, waitID, lo.FromPtr(run.CurrentStepID))
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

// An Enrollment finishes on the steps it began with, however the Automation is edited and
// published after (ADR 0049, ADR 0065): the next Enrollment begins on the new steps.
func TestAutomationEnrollmentFinishesOnItsOwnVersionAfterAnEdit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	mod := testhelper.Module[*automations.Module](env)

	early := int64(fixtures.AutomationRunPublishEditableBobID) // Bob's Enrollment, past its wait, stands on the email step
	queueStep(t, env, early)
	fs := newMailbox()
	stepper := stepperOf(env, resolvingTo(fs.sender))

	// The owner edits the steps: a wait is inserted ahead and the email is reworded. Were the
	// Enrollment to read the live steps, its index 1 would now be the new wait.
	// test writes: the edit saves the draft whose steps the Publish below makes live: its content is what the two Enrollments are told apart by
	_, err := mod.Update(ctx, acme, fixtures.AutomationJobsEditableID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID)), Steps: new(automationstep.Root(
		automationstep.New(automationstep.Wait{Seconds: 1}),
		automationstep.New(automationstep.Wait{Seconds: 2}),
		automationstep.New(automationstep.Email{Subject: "New steps", Doc: paragraphDoc("new")}),
	))})
	require.NoError(t, err)
	// test writes: publishing the edited steps is the operation under test: the next Enrollment must begin on them while the first finishes on its own version
	_, err = mod.Publish(ctx, acme, fixtures.AutomationJobsEditableID, testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID))
	require.NoError(t, err)

	late := enrollVia(t, env, fixtures.AutomationJobsEditableID, fixtures.ContactCarolID)

	env.RunQueuedSteps(t, stepper)

	recipients := fs.recipients()
	require.Equal(t, []string{fixtures.ContactBobEmail, fixtures.ContactCarolEmail}, recipients)
	assert.Equal(t, "Old steps", fs.sent()[0].Subject, "the Enrollment begun before the edit finished on its own version")
	assert.Equal(t, "New steps", fs.sent()[1].Subject, "the Enrollment begun after the edit used the new steps")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, early).ProgressState)
	assert.NotEqual(t, env.Unscoped.AutomationRun.GetX(ctx, early).VersionID, env.Unscoped.AutomationRun.GetX(ctx, late).VersionID)
}

// An Enrollment names the Step it stands on by its id (ADR 0122): a new version that inserts a
// Step above that one, keeping the ids of the rest, leaves the Enrollment on the same Step of its
// own version, and the inserted Step is never run for it. Fixture: Bob's Enrollment in the editable
// Automation, past its wait.
func TestPublishingAStepInsertedAboveLeavesTheEnrollmentOnItsStep(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	mod := testhelper.Module[*automations.Module](env)
	runID := int64(fixtures.AutomationRunPublishEditableBobID)
	queueStep(t, env, runID)
	fs := newMailbox()
	stepper := stepperOf(env, resolvingTo(fs.sender))
	live := testhelper.LatestSteps(ctx, t, env.Unscoped, fixtures.AutomationJobsEditableID)
	wait, email := live.Steps[0], live.Steps[1]
	require.Equal(t, email.ID, lo.FromPtr(env.Unscoped.AutomationRun.GetX(ctx, runID).CurrentStepID), "the Enrollment stands on the email")

	// test writes: the edit saves the draft with a Step inserted above the email, which the Publish below makes live
	_, err := mod.Update(ctx, acme, fixtures.AutomationJobsEditableID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID)), Steps: &automationstep.Path{ID: live.ID, Steps: []automationstep.Step{
		wait,
		automationstep.New(automationstep.ApplyTag{Tag: "inserted"}),
		email,
	}}})
	require.NoError(t, err)
	// test writes: publishing the version with a Step inserted above is the operation under test: the Enrollment must stay on its Step, which it names by id (ADR 0122)
	_, err = mod.Publish(ctx, acme, fixtures.AutomationJobsEditableID, testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID))
	require.NoError(t, err)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, email.ID, lo.FromPtr(run.CurrentStepID), "the Enrollment stays on its Step")
	env.RunQueuedSteps(t, stepper)

	subjects := subjectsOf(fs)
	require.Equal(t, []string{"Old steps"}, subjects)
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	assert.False(t, env.Unscoped.Tag.Query().Where(tag.Name("inserted")).ExistX(ctx), "the Step inserted above is not run for it")
}

// An End completes the Enrollment at once (ADR 0124): it ends `completed`, no exit, and the Steps
// its path holds after the End never run for it.
func TestAnEndCompletesTheEnrollmentAndTheStepsAfterItDoNotRun(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsEndsEarlyAliceID)
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	before := env.Unscoped.Tag.Query().Where(tag.Name("before-end")).ExistX(ctx)
	after := env.Unscoped.Tag.Query().Where(tag.Name("after-end")).ExistX(ctx)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	assert.True(t, before, "the Step before the End runs")
	assert.False(t, after, "the Step after the End does not run")
	records := stepRecordsOf(t, env, runID)
	beforeEnd, end := env.StepIDAt(t, runID, 0), env.StepIDAt(t, runID, 1)
	assert.Equal(t, []automationstep.ID{beforeEnd, end}, recordStepIDs(records), "the End leaves a Step record, the Step after it none")
	assert.Equal(t, []bool{true, true}, lo.Map(records, func(r *ent.AutomationStepRecord, _ int) bool { return r.LeftAt != nil }), "the End is left as it completes the Enrollment")
	assert.Equal(t, end, lo.FromPtr(run.CurrentStepID), "it ended on the End")
}

// The goal event ends the Enrollment before its next step, which then sends nothing (#751): Pia's
// payment succeeded after the failure that enrolled her (fixture), and the goal counts.
func TestAGoalEventEndsTheEnrollmentBeforeItsNextStep(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	payGoal := env.DB.Scoped(fixtures.PayGoalID)
	enrolled := int64(fixtures.AutomationRunPgRecoveryPiaID)
	queueStep(t, env, enrolled)
	paid := time.Now().Add(-time.Minute)

	// test writes: the payment_succeeded goal Event is the operation under test: it ends the Enrollment before its next step, though it came after the failure that enrolled Pia and before her first step ran
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.PayGoalID, automations.OnEventInput{
		ContactID: fixtures.ContactPayGoalPiaID,
		Event:     automations.Event{Action: "payment_succeeded", OccurredAt: paid},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, payGoal, occurrence))
	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "no step runs after the goal")
	run, err := env.Unscoped.AutomationRun.Get(ctx, enrolled)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateGoalReached, run.ProgressState)
}

// The goal Event's job ran before the trigger's (out of order): it found no Enrollment to end. The
// trigger's job then makes the Enrollment already at its goal, from the stored Event, and queues
// no step, so nothing is sent.
func TestAGoalEventHandledBeforeTheTriggerEndsTheEnrollmentWhenItIsMade(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	contactID := int64(fixtures.ContactPaidBeforeEnrolledID)
	failed := time.Now().Add(-4 * 24 * time.Hour) // the fixture's payment_succeeded is 3 days ago

	// test writes: the goal Event handled before the trigger is the out-of-order input under test: it finds no Enrollment to end
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: "payment_succeeded", OccurredAt: failed.Add(24 * time.Hour)},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, occurrence))
	// test writes: the late trigger Event is the operation under test: it must make the Enrollment already at its goal and queue no step
	startingOccurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: "payment_failed", OccurredAt: failed},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, startingOccurrence))
	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent())
	runID := enrollmentOf(t, env, fixtures.AutomationPaymentRecoveryID, contactID)
	run, err := env.Unscoped.AutomationRun.Get(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateGoalReached, run.ProgressState)
}
