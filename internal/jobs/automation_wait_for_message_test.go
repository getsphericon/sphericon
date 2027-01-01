package jobs_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// messageTimeout is how long the Wait for event of these tests waits for an open or a click.
const messageTimeout = 48 * time.Hour

// messageWait is a Wait for event on the open or click of a send Step's message: its Step and the
// ids of its arrived, timed out and unknown paths, which tag took-a, took-b and took-u.
type messageWait struct {
	step                       automationstep.Step
	arrived, timedOut, unknown automationstep.ID
}

// messageWaitOf reads the Wait for event on a message from the Step of the fixture Automation.
func messageWaitOf(t *testing.T, step automationstep.Step) messageWait {
	t.Helper()
	w := waitForEventOf(t, step)
	return messageWait{step: step, arrived: w.Arrived.ID, timedOut: w.TimedOut.ID, unknown: w.Unknown.ID}
}

// waitingOnMessage is Alice enrolled in an Automation that sends the welcome email, then waits for
// its open or click, run on a clock the test moves.
type waitingOnMessage struct {
	env     *testhelper.TestEnv
	clock   *testhelper.Clock
	stepper *automations.StepExecution
	email   automationstep.Step
	wait    messageWait
	runID   int64
}

// sentAndWaiting publishes the email and the wait for its message's engagement, enrolls Alice and
// sends her the email, which leaves her on the wait.
func sentAndWaiting(t *testing.T, e conditiontree.Engagement) waitingOnMessage {
	t.Helper()
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbWaitOpenID)
	if e == conditiontree.MessageClicked {
		auto = fixtures.AutomationJbWaitClickID
	}
	def := definitionOf(t, env, auto)
	email, wait := def.Steps[0], messageWaitOf(t, def.Steps[1])
	runID := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
	clock := testhelper.NewClock(time.Now())
	stepper := stepperAt(env, newMod(env, resolvingTo(acceptingSender())), clock.Now)
	ran := env.RunNextStep(t, stepper)
	require.True(t, ran, "the email Step ran")
	return waitingOnMessage{env: env, clock: clock, stepper: stepper, email: email, wait: wait, runID: runID}
}

// messageID is the email the Enrollment was sent.
func (w waitingOnMessage) messageID(t *testing.T) int64 {
	t.Helper()
	return sentMessageOf(t, w.env, w.runID, w.email.ID)
}

// runWait runs the job of the wait queued next, at the clock's moment.
func (w waitingOnMessage) runWait(t *testing.T) {
	t.Helper()
	ran := w.env.RunNextStep(t, w.stepper)
	require.True(t, ran, "the wait's job ran")
}

// atDeadline moves the clock to the wait's deadline, its timeout after the email was sent.
func (w waitingOnMessage) atDeadline() { w.clock.Advance(messageTimeout) }

// standsOn is the Step the Enrollment stands on.
func (w waitingOnMessage) standsOn(t *testing.T) automationstep.ID {
	t.Helper()
	return w.env.CurrentStepID(t, w.runID)
}

// took is the path the Enrollment's record of the wait says it took, "" while it waits.
func (w waitingOnMessage) took(t *testing.T) automationstep.ID {
	t.Helper()
	return tookPath(recordOf(t, w.env, w.runID, w.wait.step.ID))
}

// recordOpen records a hit with the user agent on the open pixel of the message, and nothing else:
// the stamp of the open and the Event's trigger job are left queued.
func recordOpen(t *testing.T, env *testhelper.TestEnv, messageID int64, userAgent string) {
	t.Helper()
	token, err := env.Tracker.Token(env.Tracked(t, messageID))
	require.NoError(t, err)
	hit := engagement.Hit{UserAgent: userAgent, Address: "192.0.2.10", MayRecord: func() bool { return true }}
	require.NoError(t, testhelper.Module[*engagement.Recorder](env).Open(t.Context(), token, hit))
}

// clickLink follows, as a person, a tracked link of the email message.
func clickLink(t *testing.T, env *testhelper.TestEnv, messageID int64) {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), "https://dest.test/welcome")
	require.NoError(t, err)
	_, token, _ := strings.Cut(link, "/e/c/")
	resp := follow(t, env, paths.ClickEndpoint.Link(token).String(), browserUA)
	require.Equal(t, http.StatusFound, resp.Code)
}

// openedBeforeTheWait is Alice enrolled in an Automation that sends the welcome email, tags her,
// then waits for the email's open: her email is sent and a person's open of it recorded, which
// leaves her on the tag, the Step before the wait. The open is not stamped on the message yet, and
// its Event's trigger job is left queued.
func openedBeforeTheWait(t *testing.T) waitingOnMessage {
	t.Helper()
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbWaitOpenTaggedID)
	def := definitionOf(t, env, auto)
	email, wait := def.Steps[0], messageWaitOf(t, def.Steps[2])
	runID := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
	clock := testhelper.NewClock(time.Now())
	stepper := stepperAt(env, newMod(env, resolvingTo(acceptingSender())), clock.Now)
	ran := env.RunNextStep(t, stepper)
	require.True(t, ran, "the email Step ran")
	w := waitingOnMessage{env: env, clock: clock, stepper: stepper, email: email, wait: wait, runID: runID}
	recordOpen(t, env, w.messageID(t), browserUA)
	return w
}

// An open recorded before the Enrollment reaches the wait takes arrived at once: the move that
// reaches the wait decides it, read from the recorded open even before the open is stamped on the
// message, and the job queued with it takes that path. The Step record still shows when the
// Enrollment reached the wait, its deadline, when it left and the path it took.
func TestAWaitForAnOpenTakesArrivedAtOnceWhenTheMessageWasOpenedBeforeIt(t *testing.T) {
	w := openedBeforeTheWait(t)

	w.runWait(t) // the tag, whose move reaches the wait
	w.runWait(t)

	rec := recordOf(t, w.env, w.runID, w.wait.step.ID)
	assert.Equal(t, w.wait.arrived, tookPath(rec))
	require.NotNil(t, rec.DueAt, "the record keeps the deadline")
	assert.WithinDuration(t, rec.ReachedAt.Add(messageTimeout), *rec.DueAt, 0, "reached plus the timeout")
	assert.NotNil(t, rec.LeftAt)
}

// What the wait decided as the Enrollment reached it is the path its job takes: a refusal of
// tracking that deletes the open before the job runs leaves it arrived, as the path an open took
// stays when a later refusal deletes the open (ADR 0124).
func TestTheWaitTakesThePathItDecidedOnReachingItWhateverHappenedSince(t *testing.T) {
	w := openedBeforeTheWait(t)
	w.runWait(t) // the tag, whose move reaches the wait

	// test writes: the refusal that deletes the open after the wait decided is the change under test.
	refuseTracking(t, w.env, fixtures.JcTrackID, fixtures.ContactJcTrackAliceEmail)
	w.runWait(t)

	took := w.took(t)
	assert.Equal(t, w.wait.arrived, took)
}

// An open or a click recorded during the wait wakes the Enrollment down arrived when its Event is
// handled, before the deadline.
func TestAnEngagementDuringTheWaitTakesArrivedWhenRecorded(t *testing.T) {
	for name, c := range map[string]struct {
		awaits conditiontree.Engagement
		engage func(t *testing.T, env *testhelper.TestEnv, messageID int64)
	}{
		"an open": {conditiontree.MessageOpened, func(t *testing.T, env *testhelper.TestEnv, id int64) {
			t.Helper()
			recordOpen(t, env, id, browserUA)
		}},
		"a click": {conditiontree.MessageClicked, clickLink},
	} {
		t.Run(name, func(t *testing.T) {
			w := sentAndWaiting(t, c.awaits)
			w.runWait(t)
			waiting := w.standsOn(t)

			c.engage(t, w.env, w.messageID(t))
			w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

			assert.Equal(t, w.wait.step.ID, waiting, "it waited until the engagement")
			took := w.took(t)
			assert.Equal(t, w.wait.arrived, took)
		})
	}
}

// goalOnTheAwaitedClick is Alice enrolled in an Automation that sends the welcome email, tags her,
// then waits for a click on the email, whose goal is that click: her email is sent, which leaves her
// on the tag, the Step before the wait.
func goalOnTheAwaitedClick(t *testing.T) waitingOnMessage {
	t.Helper()
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbWaitGoalClickID)
	def := definitionOf(t, env, auto)
	email, wait := def.Steps[0], messageWaitOf(t, def.Steps[2])
	runID := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
	clock := testhelper.NewClock(time.Now())
	stepper := stepperAt(env, newMod(env, resolvingTo(acceptingSender())), clock.Now)
	ran := env.RunNextStep(t, stepper)
	require.True(t, ran, "the email Step ran")
	return waitingOnMessage{env: env, clock: clock, stepper: stepper, email: email, wait: wait, runID: runID}
}

// A click that is both the goal and what the wait awaits ends the Enrollment, whichever job handles
// it first (ADR 0124, ADR 0133): the wait's own job, here run before the Event's trigger job, leaves
// the Enrollment at its goal too, never on `arrived`.
func TestAGoalOnTheAwaitedClickEndsTheEnrollment(t *testing.T) {
	for name, run := range map[string]func(t *testing.T, w waitingOnMessage){
		"clicked before the wait": func(t *testing.T, w waitingOnMessage) {
			t.Helper()
			clickLink(t, w.env, w.messageID(t))
			w.runWait(t) // the tag, whose move reaches the wait and decides its path
			w.runWait(t)
		},
		"clicked during the wait, handled at the deadline": func(t *testing.T, w waitingOnMessage) {
			t.Helper()
			w.runWait(t) // the tag, whose move reaches the wait
			clickLink(t, w.env, w.messageID(t))
			w.atDeadline()
			w.runWait(t)
		},
		"clicked during the wait, handled by the trigger job": func(t *testing.T, w waitingOnMessage) {
			t.Helper()
			w.runWait(t) // the tag, whose move reaches the wait
			clickLink(t, w.env, w.messageID(t))
			w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := goalOnTheAwaitedClick(t)

			run(t, w)

			ended := w.env.Unscoped.AutomationRun.GetX(t.Context(), w.runID)
			took := w.took(t)
			assert.Equal(t, runstate.ProgressStateGoalReached, ended.ProgressState)
			assert.Empty(t, took, "the wait took no path")
		})
	}
}

func TestAnOpenOfAnotherMessageToTheContactLeavesTheWaitActive(t *testing.T) {
	w := sentAndWaiting(t, conditiontree.MessageOpened)
	w.runWait(t)
	const otherAutomation = fixtures.AutomationJbWaitOpenTaggedID
	otherEmail := definitionOf(t, w.env, otherAutomation).Steps[0]
	otherRun := enrollmentOf(t, w.env, otherAutomation, fixtures.ContactJcTrackAliceID)
	err := stepOnce(t, w.env, w.stepper, otherRun)
	require.NoError(t, err)
	wrongMessage := sentMessageOf(t, w.env, otherRun, otherEmail.ID)

	recordOpen(t, w.env, wrongMessage, browserUA)
	w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	waiting := w.standsOn(t)
	assert.Equal(t, w.wait.step.ID, waiting)

	recordOpen(t, w.env, w.messageID(t), browserUA)
	w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	took := w.took(t)
	assert.Equal(t, w.wait.arrived, took)
}

// A machine's open leaves the Enrollment waiting, and with no open by a person it takes timed out at
// the deadline, not before.
func TestAMachineOpenLeavesTheWaitForAnOpenWaiting(t *testing.T) {
	w := sentAndWaiting(t, conditiontree.MessageOpened)
	w.runWait(t)

	recordOpen(t, w.env, w.messageID(t), scanner)
	w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	w.runWait(t)
	beforeTheDeadline := w.standsOn(t)
	w.atDeadline()
	w.runWait(t)

	assert.Equal(t, w.wait.step.ID, beforeTheDeadline, "still waiting")
	took := w.took(t)
	assert.Equal(t, w.wait.timedOut, took)
}

// The wait takes unknown at once when the app cannot know whether the message was opened: it went
// out untracked (the address refused tracking, or the Workspace tracks no address that granted
// nothing), the send Step was skipped (the address is suppressed), or the Enrollment never passed
// the send Step (it sits on a path of an earlier Branch the Enrollment did not take). The Step
// record still keeps its deadline.
func TestAWaitForAnOpenItCannotKnowOfTakesUnknownAtOnce(t *testing.T) {
	cases := []struct {
		name       string
		automation int64
		contact    int64
	}{
		{"sent untracked", fixtures.AutomationJbWaitOpenID, fixtures.ContactJcTrackDeniedID},
		{"sent untracked by the Workspace's dont_track default", fixtures.AutomationJcNoTrackWaitOpenID, fixtures.ContactJcNoTrackAliceID},
		{"skipped", fixtures.AutomationJbWaitOpenID, fixtures.ContactJcTrackSuppressedID},
		{"never passed", fixtures.AutomationJbWaitOpenNeverPassedID, fixtures.ContactJcTrackAliceID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			def := definitionOf(t, env, tc.automation)
			wait := messageWaitOf(t, def.Steps[len(def.Steps)-1])
			runID := standingOn(t, env, tc.automation, tc.contact)
			clock := testhelper.NewClock(time.Now())

			env.RunQueuedSteps(t, stepperAt(env, newMod(env, resolvingTo(acceptingSender())), clock.Now))

			rec := recordOf(t, env, runID, wait.step.ID)
			require.NotNil(t, rec.DueAt, "the record keeps the deadline")
			assert.Equal(t, wait.unknown, tookPath(rec))
			assert.WithinDuration(t, rec.ReachedAt.Add(messageTimeout), *rec.DueAt, 0, "the deadline is reached plus the timeout")
			assert.WithinDuration(t, clock.Now(), lo.FromPtr(rec.LeftAt), time.Second, "it left at once")
		})
	}
}

// A refusal of tracking recorded during the wait takes unknown at the deadline, not timed out, and
// not before it.
func TestARefusalDuringTheWaitTakesUnknownAtTheDeadline(t *testing.T) {
	w := sentAndWaiting(t, conditiontree.MessageOpened)
	w.runWait(t)

	// test writes: the refusal of tracking recorded during the wait is the change under test.
	refuseTracking(t, w.env, fixtures.JcTrackID, fixtures.ContactJcTrackAliceEmail)
	w.runWait(t)
	beforeTheDeadline := w.standsOn(t)
	w.atDeadline()
	w.runWait(t)

	assert.Equal(t, w.wait.step.ID, beforeTheDeadline, "still waiting")
	took := w.took(t)
	assert.Equal(t, w.wait.unknown, took)
}

// The report counts the Enrollments of each path of the wait, unknown included: Alice is sent the
// email tracked and never opens it, so she times out; Dena refused tracking (a fixture row), so her wait is
// unknown.
func TestTheReportCountsTheUnknownPathOfAWaitForAnOpen(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbWaitOpenID)
	wait := messageWaitOf(t, definitionOf(t, env, auto).Steps[1])
	standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
	standingOn(t, env, auto, fixtures.ContactJcTrackDeniedID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))
	figures := pathFigures(t, env, auto)

	assert.Equal(t, []externalapi.AutomationPathFigures{
		{StepID: externalapi.StepID(wait.step.ID), PathID: externalapi.StepID(wait.timedOut), Enrollments: 1},
		{StepID: externalapi.StepID(wait.step.ID), PathID: externalapi.StepID(wait.unknown), Enrollments: 1},
	}, figures)
}
