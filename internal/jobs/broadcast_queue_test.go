package jobs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The queue holds jobs for a few recipients of a sending account at a time, and the rest of a
// Broadcast waits in its recipient rows (ADR 0398).

// places is how many recipient jobs an account holds at once.
const places = 4

// surgeQueueAddresses are the addresses of the Contacts of Surge's BroadcastSurgeQueue, in the order
// they are queued.
func surgeQueueAddresses() []string {
	return lo.Times(29, func(i int) string { return fmt.Sprintf("c-%d@three.surge.test", 9041001+i) })
}

// liveJobs are Surge's recipient jobs that have not ended, oldest first.
func liveJobs(t *testing.T, env *testhelper.TestEnv) []*rivertype.JobRow {
	t.Helper()
	return lo.Filter(surgeJobs(t, env), func(j *rivertype.JobRow, _ int) bool {
		return j.State != rivertype.JobStateCompleted && j.State != rivertype.JobStateCancelled && j.State != rivertype.JobStateDiscarded
	})
}

// surgeJobs are every recipient job of Surge: the top-up also queues what other Workspaces'
// fixtures hold in their backlogs.
func surgeJobs(t *testing.T, env *testhelper.TestEnv) []*rivertype.JobRow {
	t.Helper()
	return lo.Filter(env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()), func(j *rivertype.JobRow, _ int) bool {
		return argsOfJob(t, j).WorkspaceID == fixtures.SurgeID
	})
}

func argsOfJob(t *testing.T, row *rivertype.JobRow) broadcasts.SendRecipientArgs {
	t.Helper()
	var args broadcasts.SendRecipientArgs
	require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
	return args
}

func recipientsOfJobs(t *testing.T, rows []*rivertype.JobRow) []int64 {
	t.Helper()
	return lo.Map(rows, func(j *rivertype.JobRow, _ int) int64 { return argsOfJob(t, j).RecipientID })
}

// queueRun is Surge sending through a mailbox.
type queueRun struct {
	env *testhelper.TestEnv
	box *mailbox
	mod *outboundmessages.Module
	del *broadcasts.Delivery
}

func newQueueRun(t *testing.T, opts ...testhelper.Option) *queueRun {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	box := newMailbox()
	mod := newMod(env, resolvingTo(box.sender))
	return &queueRun{env: env, box: box, mod: mod, del: deliveryOf(env, mod)}
}

// send claims the draft of Surge as a person's Send does.
func (r *queueRun) send(t *testing.T, id int64) {
	t.Helper()
	s := r.env.DB.Scoped(fixtures.SurgeID)
	// test writes: the Send whose plan fills the places is the operation under test
	_, err := testhelper.Module[*broadcasts.Module](r.env).Send(t.Context(), s, id, testhelper.BroadcastRevisionIn(t.Context(), t, s, id))
	require.NoError(t, err)
}

// planned sends the draft, works its plan alone and returns its Recipients, in the order they are
// queued.
func (r *queueRun) planned(t *testing.T, id int64) []int64 {
	t.Helper()
	r.send(t, id)
	r.env.PlanQueuedBroadcastsThrough(t, r.mod)
	return r.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(id)).Order(ent.Asc(broadcastrecipient.FieldID)).IDsX(t.Context())
}

func (r *queueRun) topUp(t *testing.T) {
	t.Helper()
	// test writes: the top-up is the operation under test: every caller asserts what it queues
	require.NoError(t, r.del.TopUp(t.Context(), r.env.Unscoped))
}

// surgeSent is the addresses Surge sent to.
func (r *queueRun) surgeSent() []string {
	return lo.Filter(r.box.recipients(), func(to string, _ int) bool { return strings.HasSuffix(to, ".surge.test") })
}

// sentOnce requires one message to each of the addresses.
func (r *queueRun) sentOnce(t *testing.T, addresses []string) {
	t.Helper()
	sent := r.surgeSent()
	assert.ElementsMatch(t, addresses, sent, "each Recipient is sent to once")
}

func (r *queueRun) state(t *testing.T, id int64) sendstate.State {
	t.Helper()
	return r.env.Unscoped.Broadcast.GetX(t.Context(), id).SendState
}

// queued is the Recipients of the jobs that have not ended, and ever the Recipients of every job.
func queued(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return recipientsOfJobs(t, liveJobs(t, env))
}

func ever(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return recipientsOfJobs(t, surgeJobs(t, env))
}

func TestAnAccountHoldsAFewJobsWhateverTheAudience(t *testing.T) {
	r := newQueueRun(t)
	var during [][]int64
	send := r.box.sender.SendFunc
	r.box.sender.SendFunc = func(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
		during = append(during, queued(t, r.env)) //nolint:contextcheck // the read is the test's own, on t.Context
		return send(ctx, msg)
	}

	ids := r.planned(t, fixtures.BroadcastSurgeQueueID)

	first := queued(t, r.env)
	require.ElementsMatch(t, ids[:places], first)
	err := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, err)

	// Each send finds the queue holding its own job and the next ones of the backlog, no more.
	windows := lo.Map(ids, func(_ int64, i int) []int64 { return lo.Slice(ids, i, i+places) })
	assert.Equal(t, windows, during)
	r.sentOnce(t, surgeQueueAddresses())
	state := r.state(t, fixtures.BroadcastSurgeQueueID)
	assert.Equal(t, sendstate.Sent, state)
}

// Fills that meet count the places one after the other, so none queues a Recipient the other did.
func TestJobsThatEndAtOnceQueueNoRecipientTwice(t *testing.T) {
	r := newQueueRun(t, testhelper.Committed())
	id := int64(fixtures.BroadcastSurgeQueueID)
	ids := r.planned(t, id)
	// Every place is empty again, so both fills have something to queue.
	r.env.DeleteJobs(t, broadcasts.SendRecipientArgs{})
	ctx := t.Context()
	s := r.env.DB.Scoped(fixtures.SurgeID)
	key := broadcasts.ConnectionPlacesKey(fixtures.SurgeID, fixtures.ConnectionSurgeID)
	fill := func() error {
		// test writes: fills that meet are the operation under test
		return r.del.Fill(ctx, s, id)
	}

	filled := r.env.QueueBehindKey(t, key,
		testhelper.Writer{Name: "one fill", Run: fill}, testhelper.Writer{Name: "another", Run: fill})

	require.Equal(t, map[string]error{"one fill": nil, "another": nil}, filled)
	first := liveJobs(t, r.env)
	firstRecipients := recipientsOfJobs(t, first)
	require.ElementsMatch(t, ids[places:2*places], firstRecipients)

	attempt := func(row *rivertype.JobRow) func() error {
		args := argsOfJob(t, row)
		return func() error {
			// test writes: attempts that end together are the operation under test
			return r.del.DeliverRecipient(ctx, s, args, jobrun.Attempt{Number: 1, Limit: broadcasts.RecipientAttempts}).Err
		}
	}
	ended := r.env.QueueBehindKey(t, key,
		testhelper.Writer{Name: "one job", Run: attempt(first[0])}, testhelper.Writer{Name: "another", Run: attempt(first[1])})

	require.Equal(t, map[string]error{"one job": nil, "another": nil}, ended)
	all := ever(t, r.env)
	assert.ElementsMatch(t, ids[places:2*places+2], all, "one job for a Recipient, and each place a send gave up is taken once")
}

// A process that dies between a send and the refill leaves a job that never ends. Its Recipient is
// decided, so it holds no place, and the top-up fills it. Rescued, the job sends nothing again.
func TestALostRefillIsToppedUpAndSendsNoOneTwice(t *testing.T) {
	r := newQueueRun(t)
	ids := r.planned(t, fixtures.BroadcastSurgeQueueID)
	// test writes: the send without the refill is the crash under test
	err := r.del.SendRecipient(t.Context(), r.env.DB.Scoped(fixtures.SurgeID), ids[0])
	require.NoError(t, err)

	r.topUp(t)

	live := queued(t, r.env)
	assert.ElementsMatch(t, ids[:places+1], live, "the dead job and a full set of places")
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)
	r.sentOnce(t, surgeQueueAddresses())
}

// A process that dies during a send leaves its job running. It holds its place no longer than a job
// may run.
func TestAJobRunningLongerThanAJobMayHoldsNoPlace(t *testing.T) {
	r := newQueueRun(t)
	ids := r.planned(t, fixtures.BroadcastSurgeQueueID)
	// test writes: river stamps a running job itself; a dead process's is the state under test
	r.env.StampJobsRunning(t, broadcasts.SendRecipientArgs{}.Kind(), time.Second)
	r.topUp(t)
	held := queued(t, r.env)
	assert.ElementsMatch(t, ids[:places], held, "a running job holds its place")

	// test writes: the same job, running longer than a job may
	r.env.StampJobsRunning(t, broadcasts.SendRecipientArgs{}.Kind(), 2*time.Minute)
	r.topUp(t)
	freed := queued(t, r.env)
	assert.ElementsMatch(t, ids[:2*places], freed)
}

func TestACancelMidwayQueuesNoFurtherRecipient(t *testing.T) {
	r := newQueueRun(t)
	ids := r.planned(t, fixtures.BroadcastSurgeQueueID)
	// test writes: the Cancel midway is the operation under test
	_, err := testhelper.Module[*broadcasts.Module](r.env).Cancel(t.Context(), r.env.DB.Scoped(fixtures.SurgeID), fixtures.BroadcastSurgeQueueID)
	require.NoError(t, err)

	r.topUp(t)
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)

	sent := r.surgeSent()
	assert.Empty(t, sent)
	all := ever(t, r.env)
	assert.ElementsMatch(t, ids[:places], all)
}

// suspend holds Surge's Broadcasts until the returned lift.
func (r *queueRun) suspend(t *testing.T) (lift func()) {
	t.Helper()
	suspender := testhelper.Module[*suspension.Suspender](r.env)
	// test writes: the Hold is the operation under test
	_, err := suspender.Suspend(t.Context(), fixtures.SurgeID, suspension.SuspendInput{By: suspension.System, Reason: "abuse report"})
	require.NoError(t, err)
	return func() {
		// test writes: the lift of the Hold is the operation under test
		_, err := suspender.Unsuspend(t.Context(), fixtures.SurgeID, suspension.System)
		require.NoError(t, err)
	}
}

// A held Broadcast queues nothing more, and once the Hold lifts every Recipient is sent to once.
func TestAHeldBroadcastQueuesNothingUntilItLiftsAndThenSendsEveryoneOnce(t *testing.T) {
	r := newQueueRun(t)
	r.planned(t, fixtures.BroadcastSurgeQueueID)
	lift := r.suspend(t)

	held := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.ErrorIs(t, held, testhelper.ErrBroadcastWaits)
	before := ever(t, r.env)
	r.topUp(t)
	after := ever(t, r.env)
	assert.Equal(t, before, after, "a held Broadcast gets no job")
	sent := r.surgeSent()
	assert.Empty(t, sent)

	lift()
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)

	r.sentOnce(t, surgeQueueAddresses())
}

// A held Broadcast whose jobs are gone gets one again, so that a Hold that lifts by itself is found
// to have lifted.
func TestAHeldBroadcastWithNoJobGetsExactlyOne(t *testing.T) {
	r := newQueueRun(t)
	ids := r.planned(t, fixtures.BroadcastSurgeQueueID)
	r.suspend(t)
	held := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.ErrorIs(t, held, testhelper.ErrBroadcastWaits)
	r.env.DeleteJobs(t, broadcasts.SendRecipientArgs{})

	r.topUp(t)
	r.topUp(t)

	live := queued(t, r.env)
	assert.Equal(t, ids[places:places+1], live)
}

// Recipients that are skipped send nothing, so the Hold is not cleared by them: each still gives the
// next its job as it ends.
func TestSkippedRecipientsAfterAHoldQueueTheNextAsTheyEnd(t *testing.T) {
	r := newQueueRun(t)
	r.planned(t, fixtures.BroadcastSurgeQueueID)
	lift := r.suspend(t)
	held := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.ErrorIs(t, held, testhelper.ErrBroadcastWaits)
	suppress := testhelper.Module[*suppressions.Module](r.env)
	for _, address := range surgeQueueAddresses() {
		// test writes: every Recipient stops being sendable while the Broadcast is held
		_, err := suppress.AddManual(t.Context(), r.env.DB.Scoped(fixtures.SurgeID), channels.Email, address)
		require.NoError(t, err)
	}

	lift()
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)

	state := r.state(t, fixtures.BroadcastSurgeQueueID)
	assert.Equal(t, sendstate.Sent, state, "no Recipient waits for the top-up")
}

// The rows of a plan are written together: one that dies with part of its audience written would
// leave the rest out of a Broadcast that ends as sent.
func TestAPlanThatDiesMidwayLeavesNoOneOut(t *testing.T) {
	r := newQueueRun(t, testhelper.Committed())
	id := int64(fixtures.BroadcastSurgeFresh1001ID)
	// The 1,001st Contact of the audience, in the second batch the plan writes.
	allow := r.env.RefuseRecipient(t, 9041000)
	r.send(t, id)

	died := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)

	require.ErrorContains(t, died, "refused")
	r.topUp(t)
	early := ever(t, r.env)
	require.Empty(t, early, "nothing is queued of a plan that did not finish")
	allow()
	r.env.PlanQueuedBroadcastsThrough(t, r.mod)
	var contacts []int64
	require.NoError(t, r.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).
		Select(broadcastrecipient.FieldContactID).Scan(t.Context(), &contacts))
	assert.ElementsMatch(t, lo.RangeFrom(int64(9040000), 1001), contacts)
	state := r.state(t, id)
	assert.Equal(t, sendstate.Sending, state)
}

// A Broadcast larger than what the Provider limit lets Broadcasts send in 24 hours sends that part, 18
// of a maximum of 20, waits as sending with no Hold, and goes on by itself once the messages come back.
func TestABroadcastSendsItsPartOfTheDayWaitsAndGoesOnByItself(t *testing.T) {
	c := testhelper.NewClock(time.Now())
	r := newQueueRun(t, testhelper.WithClock(c.Now))
	r.planned(t, fixtures.BroadcastSurgeQueueDailyID)

	waits := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)

	require.ErrorIs(t, waits, testhelper.ErrBroadcastWaits)
	sent := r.surgeSent()
	assert.ElementsMatch(t, surgeQueueAddresses()[:18], sent)
	b := r.env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastSurgeQueueDailyID)
	assert.Equal(t, sendstate.Sending, b.SendState)
	assert.Nil(t, b.HoldReason)

	c.Advance(25 * time.Hour)
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)

	require.NoError(t, delivered)
	r.sentOnce(t, surgeQueueAddresses())
	state := r.state(t, fixtures.BroadcastSurgeQueueDailyID)
	assert.Equal(t, sendstate.Sent, state)
}

// While the provider answers that its own daily quota is spent, the messages it refuses count for
// nothing here (ADR 0406), yet the Broadcast does not run on through its backlog: the few jobs of the
// account sleep for an hour in their places, and the rest of the audience waits.
func TestAQuotaSpentAtTheProviderDoesNotRunThroughTheBacklog(t *testing.T) {
	r := newQueueRun(t)
	ids := r.planned(t, fixtures.BroadcastSurgeQueueDailyID)
	r.box.err = messaging.ErrQuotaExceeded

	r.env.WorkDueRecipientJobsThrough(t, r.mod)
	r.topUp(t)
	r.env.WorkDueRecipientJobsThrough(t, r.mod)

	asked := r.surgeSent()
	assert.ElementsMatch(t, surgeQueueAddresses()[:places], asked, "the provider is called for the jobs in their places alone")
	given := ever(t, r.env)
	assert.ElementsMatch(t, ids[:places], given, "no other Recipient was given a job")
	for _, job := range surgeJobs(t, r.env) {
		assert.Equal(t, rivertype.JobStateScheduled, job.State)
		asleep := time.Until(job.ScheduledAt)
		assert.Greater(t, asleep, 50*time.Minute, "asleep until the provider may have room")
	}
}

// The queue holds what the horizon holds at the account's limit: 500 sends at 50 a second.
func TestAFastLimitQueuesWhatTheHorizonHolds(t *testing.T) {
	c := testhelper.NewClock(time.Now())
	r := newQueueRun(t, testhelper.WithClock(c.Now))
	start := c.Now()

	r.planned(t, fixtures.BroadcastSurgeFast1001ID)

	jobs := liveJobs(t, r.env)
	last := lo.MaxBy(jobs, func(a, b *rivertype.JobRow) bool { return a.ScheduledAt.After(b.ScheduledAt) })
	furthest := last.ScheduledAt.Sub(start)
	assert.Greater(t, furthest, 9*time.Second)
	// The database keeps a moment to the microsecond.
	assert.LessOrEqual(t, furthest, 10*time.Second+time.Microsecond)
}

// Broadcasts of one account take turns, so a short one is not held up behind a large one; one
// through another account has places of its own.
func TestALargeBroadcastHoldsUpNoOther(t *testing.T) {
	cases := []struct {
		name  string
		other int64
		// next is what gives the other Broadcast its place.
		next func(t *testing.T, r *queueRun)
	}{
		{
			name:  "through the same account",
			other: fixtures.BroadcastSurgeShortID,
			next: func(t *testing.T, r *queueRun) {
				t.Helper()
				first := argsOfJob(t, liveJobs(t, r.env)[0])
				// test writes: one attempt, whose place the refill gives away
				out := r.del.DeliverRecipient(t.Context(), r.env.DB.Scoped(fixtures.SurgeID), first, jobrun.Attempt{Number: 1, Limit: broadcasts.RecipientAttempts})
				require.NoError(t, out.Err)
			},
		},
		{
			name:  "through another account",
			other: fixtures.BroadcastSurgeShortFastID,
			next:  func(t *testing.T, _ *queueRun) { t.Helper() },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newQueueRun(t)
			r.planned(t, fixtures.BroadcastSurgeQueueID)
			short := r.planned(t, c.other)

			c.next(t, r)

			live := queued(t, r.env)
			assert.Contains(t, live, short[0])
		})
	}
}

// A Recipient deferred by a limit of its own keeps no job while it waits, and is queued and sent to
// once its wait is over.
func TestADeferredRecipientGivesUpItsPlaceAndIsSentLater(t *testing.T) {
	c := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	c.Set(nextAt(newYork, env.FixturesNow(), 10))
	ctx := t.Context()
	mod := testhelper.Module[*outboundmessages.Module](env)
	del := deliveryOf(env, mod)
	id := int64(fixtures.BroadcastJcWindowHelloID)
	dot := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactJcWindowDotID)).OnlyX(ctx)
	recipients := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(id)).Order(ent.Asc(broadcastrecipient.FieldID)).AllX(ctx)
	for _, rec := range recipients {
		// test writes: a first attempt for each Recipient, which defers the one outside the window
		out := del.DeliverRecipient(ctx, env.DB.Scoped(fixtures.JcWindowID), broadcasts.SendRecipientArgs{
			WorkspaceID: fixtures.JcWindowID, BroadcastID: id, RecipientID: rec.ID,
		}, jobrun.Attempt{Number: 1, Limit: broadcasts.RecipientAttempts})
		require.NoError(t, out.Err)
	}

	waiting := env.Unscoped.BroadcastRecipient.GetX(ctx, dot.ID)
	require.NotNil(t, waiting.DeferredUntil)
	require.NotNil(t, waiting.QueueAt)
	assert.Equal(t, *waiting.DeferredUntil, *waiting.QueueAt)
	live := env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind())
	assert.Empty(t, live, "no job waits with it")

	c.Set(*waiting.QueueAt)
	// test writes: the top-up is the operation under test
	require.NoError(t, del.TopUp(ctx, env.Unscoped))
	again := recipientsOfJobs(t, env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()))
	require.Contains(t, again, dot.ID)
	sent := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.NoError(t, sent)

	texted := lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactJcWindowAdaPhone, fixtures.ContactJcWindowDotPhone}, texted)
	state := env.Unscoped.Broadcast.GetX(ctx, id).SendState
	assert.Equal(t, sendstate.Sent, state)
}
