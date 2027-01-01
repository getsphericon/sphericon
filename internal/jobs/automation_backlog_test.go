package jobs_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The queue holds jobs for a few Enrollments of a sending account at a time, and the rest wait on their
// rows (ADR 0419). Surge sends through two accounts: the default one, whose places are four, and one of
// 50 a second.

// stepRun is Surge's Automations sending through a mailbox.
type stepRun struct {
	env   *testhelper.TestEnv
	box   *mailbox
	clock *testhelper.Clock
	steps *automations.StepExecution
}

func newStepRun(t *testing.T) *stepRun {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	box := newMailbox()
	box.sender.DefaultFromFunc = func() (emailaddress.Address, string) {
		return "hello@" + fixtures.SendingDomainSurgeDomain, "Surge"
	}
	return &stepRun{env: env, box: box, clock: clock, steps: stepperAt(env, newMod(env, resolvingTo(box.sender)), clock.Now)}
}

func (r *stepRun) surge() *scoped.Scoped { return scoped.New(r.env.DB, fixtures.SurgeID) }

// surgeContact is the nth of Surge's Contacts at three.surge.test, and surgeAddress its address.
func surgeContact(n int) int64 { return 9041001 + int64(n) }

func surgeAddress(n int) string { return fmt.Sprintf("c-%d@three.surge.test", surgeContact(n)) }

// addresses are those of n of Surge's Contacts from the one numbered from.
func addresses(from, n int) []string {
	return lo.Map(lo.RangeFrom(from, n), func(i, _ int) string { return surgeAddress(i) })
}

// enter enrolls n of Surge's Contacts, from the one numbered from, in the Automation by its trigger, and
// returns their Enrollments in that order.
func (r *stepRun) enter(t *testing.T, automationID int64, from, n int) []int64 {
	t.Helper()
	trigger := triggerOf(t, r.env, automationID)
	return lo.Map(lo.RangeFrom(from, n), func(i, _ int) int64 {
		occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, r.env, fixtures.SurgeID, automations.OnEventInput{
			ContactID: surgeContact(i), Event: automations.Event{Action: trigger, OccurredAt: r.clock.Now()},
		})
		// test writes: the entries whose sends share the places of an account are the operation under test
		require.NoError(t, r.steps.OnEvent(t.Context(), r.surge(), occurrence))
		return enrollmentOf(t, r.env, automationID, surgeContact(i))
	})
}

// run works the oldest n step jobs.
func (r *stepRun) run(t *testing.T, n int) {
	t.Helper()
	for range n {
		ran := r.env.RunNextStep(t, r.steps)
		require.True(t, ran)
	}
}

// queuedRuns are the Enrollments of the step jobs that have not ended, oldest job first.
func (r *stepRun) queuedRuns(t *testing.T) []int64 {
	t.Helper()
	return lo.Map(r.env.JobRowsOf(t, automations.RunStepArgs{}.Kind()), func(row *rivertype.JobRow, _ int) int64 {
		var args automations.RunStepArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.RunID
	})
}

func (r *stepRun) enrollment(t *testing.T, runID int64) *ent.AutomationRun {
	t.Helper()
	return r.env.Unscoped.AutomationRun.GetX(t.Context(), runID)
}

// waiting are the Enrollments of runIDs that stand in the backlog, by id.
func (r *stepRun) waiting(t *testing.T, runIDs []int64) []int64 {
	t.Helper()
	return r.env.Unscoped.AutomationRun.Query().
		Where(automationrun.IDIn(runIDs...), automationrun.QueueAtNotNil()).
		Order(ent.Asc(automationrun.FieldID)).IDsX(t.Context())
}

// An account's backlog stands outside the queue, so the send of another account is not behind it: it
// goes once the few jobs of the first that were queued before it have run.
func TestABacklogOfOneAccountDoesNotHoldUpTheSendOfAnother(t *testing.T) {
	r := newStepRun(t)
	r.enter(t, fixtures.AutomationSurgeHelloID, 0, 12)
	r.enter(t, fixtures.AutomationSurgeFastID, 12, 1)

	r.run(t, places+1)

	sent := r.box.recipients()
	assert.ElementsMatch(t, append(addresses(0, places), surgeAddress(12)), sent)
}

// Each job that ends gives its place to the Enrollment waiting longest, whichever route of the account
// it takes: the default Integration, or the same one by its id.
func TestAnAccountsSendsGoInTheOrderTheyWaited(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 6)
	r.clock.Advance(time.Millisecond)
	runs = append(runs, r.enter(t, fixtures.AutomationSurgeNamedID, 6, 2)...)
	r.clock.Advance(time.Millisecond)
	runs = append(runs, r.enter(t, fixtures.AutomationSurgeHelloID, 8, 2)...)

	first := r.queuedRuns(t)
	assert.Equal(t, runs[:places], first)
	outside := r.waiting(t, runs)
	assert.ElementsMatch(t, runs[places:], outside)

	r.env.RunQueuedSteps(t, r.steps)

	sent := r.box.recipients()
	assert.Equal(t, addresses(0, 10), sent, "in turn, and each once")
	left := r.waiting(t, runs)
	assert.Empty(t, left)
}

// An Enrollment in the backlog reads since when it waits and why, as one whose send is deferred does
// (ADR 0178), and its message keeps both. One whose job was queued at once has not waited.
func TestAnEnrollmentInTheBacklogShowsItsWait(t *testing.T) {
	r := newStepRun(t)
	arrived := r.clock.Now()
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, places+1)

	atOnce, behind := r.enrollment(t, runs[0]), r.enrollment(t, runs[places])
	assert.Nil(t, atOnce.DeferredSince)
	assert.Nil(t, atOnce.DeferralCause)
	require.NotNil(t, behind.DeferredSince)
	assert.WithinDuration(t, arrived, *behind.DeferredSince, time.Microsecond)
	assert.Equal(t, deferralcause.SlowDown, lo.FromPtr(behind.DeferralCause), "an account with no Provider limit waits for its provider's calls")

	r.clock.Advance(time.Minute)
	r.env.RunQueuedSteps(t, r.steps)

	message := r.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runs[places])).OnlyX(t.Context())
	require.NotNil(t, message.DeferredSince)
	assert.WithinDuration(t, arrived, *message.DeferredSince, time.Microsecond)
	assert.Equal(t, deferralcause.SlowDown, lo.FromPtr(message.DeferralCause))
	sent := r.enrollment(t, runs[places])
	assert.Nil(t, sent.DeferredSince, "it waits no longer")
}

// An account with a Provider limit waits for it.
func TestAnEnrollmentBehindAProviderLimitSaysSo(t *testing.T) {
	r := newStepRun(t)

	runs := r.enter(t, fixtures.AutomationSurgeFastID, 0, 26)

	queued := r.queuedRuns(t)
	assert.Equal(t, runs[:25], queued, "half a second of 50 a second")
	behind := r.enrollment(t, runs[25])
	assert.Equal(t, deferralcause.ProviderLimit, lo.FromPtr(behind.DeferralCause))
}

// A process that dies between a send and the refill leaves its place empty. The top-up of a process
// started since fills it, and the dead one's job, run again, sends nothing twice.
func TestALostRefillOfAnAccountIsToppedUpAfterARestart(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 7)
	// test writes: the Step without the refill that follows it is the crash under test
	err := r.steps.Step(t.Context(), r.surge(), runs[0], r.env.CurrentStepID(t, runs[0]))
	require.NoError(t, err)
	restarted := stepperAt(r.env, newMod(r.env, resolvingTo(r.box.sender)), r.clock.Now)

	topUpSteps(t, r.env, restarted)

	queued := r.queuedRuns(t)
	assert.Equal(t, runs[:places+1], queued, "the dead job and a full set of places")
	r.env.RunQueuedSteps(t, restarted)
	sent := r.box.recipients()
	assert.Equal(t, addresses(0, 7), sent)
}

// The jobs that would have queued the rest are gone: the top-up queues the next ones.
func TestEnrollmentsWhoseJobsAreGoneAheadOfThemAreToppedUp(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 6)
	r.env.DeleteJobs(t, automations.RunStepArgs{})

	topUpSteps(t, r.env, r.steps)
	topUpSteps(t, r.env, r.steps)

	queued := r.queuedRuns(t)
	assert.Equal(t, runs[places:], queued, "each once")
	r.env.RunQueuedSteps(t, r.steps)
	sent := r.box.recipients()
	assert.Equal(t, addresses(places, 2), sent)
}

// An Enrollment that a release with no backlog ended keeps its place in it, and gets no job.
func TestAnEnrollmentEndedWithItsPlaceInTheBacklogGetsNoJob(t *testing.T) {
	r := newStepRun(t)
	left := r.enrollment(t, fixtures.AutomationRunSurgeLeftBehindID)
	require.NotNil(t, left.QueueAt)

	topUpSteps(t, r.env, r.steps)

	queued := r.queuedRuns(t)
	assert.Empty(t, queued)
}

// An exit and an Erasure take an Enrollment out of the backlog, as they end one that has a job.
func TestAnExitAndAnErasureEndAnEnrollmentInTheBacklog(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 7)
	// test writes: the exit is the operation under test
	exited, err := r.env.ExitEnrollment(t.Context(), r.surge(), fixtures.AutomationSurgeHelloID, surgeContact(4))
	require.NoError(t, err)
	require.True(t, exited)
	// test writes: the Erasure is the operation under test
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](r.env).Erase(t.Context(), r.surge(),
		contacterasure.Identifier{ContactID: surgeContact(5)}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))

	ended := r.enrollment(t, runs[4])
	assert.Equal(t, runstate.ProgressStateExited, ended.ProgressState)
	assert.Nil(t, ended.DeferredSince)
	outside := r.waiting(t, runs)
	assert.Equal(t, runs[6:], outside)

	r.env.RunQueuedSteps(t, r.steps)

	sent := r.box.recipients()
	assert.Equal(t, append(addresses(0, places), surgeAddress(6)), sent)
}

// A deactivation ends the Enrollments in the backlog with those that have a job, and the places they
// held go to the other Automation of the account.
func TestADeactivationEmptiesTheBacklogOfItsAutomation(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 6)
	other := r.enter(t, fixtures.AutomationSurgeNamedID, 6, 1)
	// test writes: the deactivation is the operation under test
	_, err := testhelper.Module[*automations.Module](r.env).Deactivate(t.Context(), r.surge(), fixtures.AutomationSurgeHelloID)
	require.NoError(t, err)

	outside := r.waiting(t, append(runs, other...))
	assert.Equal(t, other, outside)
	r.env.RunQueuedSteps(t, r.steps)

	sent := r.box.recipients()
	assert.Equal(t, []string{surgeAddress(6)}, sent)
}

// A held send asks again later and takes no place meanwhile, so every Enrollment comes to know of the
// Hold. Once it lifts, each is sent to once.
func TestAHoldReachesTheBacklogAndEveryoneIsSentToOnceAfterIt(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 6)
	suspender := testhelper.Module[*suspension.Suspender](r.env)
	// test writes: the Hold is the operation under test
	_, err := suspender.Suspend(t.Context(), fixtures.SurgeID, suspension.SuspendInput{By: suspension.System, Reason: "abuse report"})
	require.NoError(t, err)

	// The four jobs, and then in turn each of the first two held ones, asking again, and a job of the backlog.
	r.run(t, places+4)

	early := r.box.recipients()
	assert.Empty(t, early)
	queued := r.queuedRuns(t)
	assert.ElementsMatch(t, runs, queued)
	for _, at := range r.env.JobSchedules(t, automations.RunStepArgs{}.Kind()) {
		assert.Greater(t, at.Sub(r.clock.Now()), 10*time.Minute, "asleep until it asks again")
	}

	// test writes: the lift of the Hold is the operation under test
	_, err = suspender.Unsuspend(t.Context(), fixtures.SurgeID, suspension.System)
	require.NoError(t, err)
	r.env.RunQueuedSteps(t, r.steps)

	sent := r.box.recipients()
	assert.ElementsMatch(t, addresses(0, 6), sent)
}

// While the provider asks to slow down, the jobs of the account sleep in their places and the rest wait
// behind them. A job past the places, as a release with no backlog queued them all, goes to the backlog.
func TestADeferredSendKeepsItsPlaceAndOnePastThePlacesWaitsInTheBacklog(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, places+2)
	r.box.err = messaging.ErrQuotaExceeded
	past := runs[places]
	// test writes: the run of a job past the places is the operation under test
	err := r.steps.Step(t.Context(), r.surge(), past, r.env.CurrentStepID(t, past))
	require.NoError(t, err)

	queued := r.queuedRuns(t)
	assert.Equal(t, runs[:places], queued, "it gets no job")
	back := r.enrollment(t, past)
	require.NotNil(t, back.QueueAt)
	assert.Equal(t, back.ResumeAt, back.QueueAt, "it may have one when its wait ends")

	r.run(t, places)

	queued = r.queuedRuns(t)
	assert.Equal(t, runs[:places], queued, "the same Enrollments hold the places")
	outside := r.waiting(t, runs)
	assert.Equal(t, runs[places:], outside)
}

// The backoff of a failing send grows to days. It holds no place meanwhile, even that of an Enrollment
// that had waited for its account before, so the sends behind it go on.
func TestASendThatFailedHoldsNoPlaceWhileItSleeps(t *testing.T) {
	r := newStepRun(t)
	runs := r.enter(t, fixtures.AutomationSurgeHelloID, 0, 3*places)
	r.clock.Advance(time.Minute)
	r.run(t, places)
	waited := r.enrollment(t, runs[places])
	require.NotNil(t, waited.DeferralCause)
	r.env.StampJobsRetryable(t, automations.RunStepArgs{}.Kind(), time.Hour)

	topUpSteps(t, r.env, r.steps)

	queued := r.queuedRuns(t)
	assert.Equal(t, runs[places:], queued)
}

// The end of one Enrollment's send queues the job of another, which must keep the chain it arrived in: in
// the first one's, what it publishes would pass through that one's Automations (`cycle`, ADR 0127).
func TestAJobQueuedFromTheBacklogKeepsTheChainItArrivedIn(t *testing.T) {
	r := newStepRun(t)
	r.enter(t, fixtures.AutomationSurgeHelloID, 0, places)
	named := r.enter(t, fixtures.AutomationSurgeNamedID, places, 1)
	before := chainsOfJobs(t, r.env)
	behind := r.enrollment(t, named[0])
	var arrived jobChain
	require.NoError(t, json.Unmarshal(behind.QueueChain, &arrived))
	require.NotEmpty(t, arrived.Correlation)

	r.run(t, 1)

	queued := r.queuedRuns(t)
	require.Equal(t, named, queued[len(queued)-1:])
	chains := chainsOfJobs(t, r.env)
	assert.Equal(t, arrived, chains[len(chains)-1])
	assert.NotContains(t, before, arrived, "no other Enrollment's")
}

// jobChain is the chain of events a job's metadata names.
type jobChain struct {
	Correlation string  `json:"correlation_id"`
	Automations []int64 `json:"automations"`
}

func chainsOfJobs(t *testing.T, env *testhelper.TestEnv) []jobChain {
	t.Helper()
	return lo.Map(env.JobRowsOf(t, automations.RunStepArgs{}.Kind()), func(row *rivertype.JobRow, _ int) jobChain {
		var chain jobChain
		require.NoError(t, json.Unmarshal(row.Metadata, &chain))
		return chain
	})
}
