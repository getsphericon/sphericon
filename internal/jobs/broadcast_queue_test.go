package jobs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The queue holds jobs for a few recipients of a sending account at a time, and the rest of a
// Broadcast waits in its recipient rows (ADR 0397).

// places is how many recipient jobs an account holds at once.
const places = 4

// backlogAddress is the address of the i-th Recipient backlogOf gives a Broadcast.
func backlogAddress(broadcastID int64, i int) string {
	return fmt.Sprintf("backlog%d-%d@example.com", broadcastID, i)
}

// backlogAddresses are the addresses of the first n of them.
func backlogAddresses(broadcastID int64, n int) []string {
	return lo.Times(n, func(i int) string { return backlogAddress(broadcastID, i) })
}

// backlogOf gives the sending Broadcast n Recipients of its own, waiting in the backlog as a plan
// leaves them, and returns their ids, in the order they are queued.
func backlogOf(t *testing.T, env *testhelper.TestEnv, broadcastID int64, n int) []int64 {
	t.Helper()
	workspaceID := env.Unscoped.Broadcast.GetX(t.Context(), broadcastID).WorkspaceID
	var ids []int64
	// test writes: the backlog the top-up reads is the input under test, larger than any fixture holds
	require.NoError(t, env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(workspaceID), func(ts *ent.Scoped, _ events.Publisher) error {
		for i := range n {
			// test writes: a Contact for each Recipient of the backlog under test
			c, err := ts.Contact().Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(backlogAddress(broadcastID, i))).Save(t.Context())
			if err != nil {
				return err
			}
			// test writes: the backlog itself is the input under test
			r, err := ts.BroadcastRecipient().Create().SetBroadcastID(broadcastID).SetContactID(c.ID).SetQueueAt(time.Now()).Save(t.Context())
			if err != nil {
				return err
			}
			ids = append(ids, r.ID)
		}
		return nil
	}))
	return ids
}

// liveJobs are the recipient jobs that have not ended, oldest first.
func liveJobs(t *testing.T, env *testhelper.TestEnv) []*rivertype.JobRow {
	t.Helper()
	return lo.Filter(env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()), func(j *rivertype.JobRow, _ int) bool {
		return j.State != rivertype.JobStateCompleted && j.State != rivertype.JobStateCancelled && j.State != rivertype.JobStateDiscarded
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

// queueRun is Acme's sending email Broadcast over a mailbox, with a backlog of its own.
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

func (r *queueRun) topUp(t *testing.T) {
	t.Helper()
	// test writes: the top-up is the operation under test: every caller asserts what it queues
	require.NoError(t, r.del.TopUp(t.Context(), r.env.Unscoped))
}

// sentOnce requires one message to each of the addresses.
func (r *queueRun) sentOnce(t *testing.T, addresses []string) {
	t.Helper()
	sent := r.box.recipients()
	assert.ElementsMatch(t, addresses, sent, "each Recipient is sent to once")
}

// queued is the Recipients of the jobs that have not ended, and ever the Recipients of every job.
func queued(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return recipientsOfJobs(t, liveJobs(t, env))
}

func ever(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	return recipientsOfJobs(t, env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()))
}

func TestAnAccountHoldsAFewJobsWhateverTheAudience(t *testing.T) {
	r := newQueueRun(t)
	ids := backlogOf(t, r.env, fixtures.BroadcastSendingID, 30)
	var during [][]int64
	send := r.box.sender.SendFunc
	r.box.sender.SendFunc = func(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
		during = append(during, queued(t, r.env)) //nolint:contextcheck // the read is the test's own, on t.Context
		return send(ctx, msg)
	}

	r.topUp(t)
	first := queued(t, r.env)
	require.ElementsMatch(t, ids[:places], first)
	err := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, err)

	// Each send finds the queue holding its own job and the next ones of the backlog, no more.
	windows := lo.Map(ids, func(_ int64, i int) []int64 { return lo.Slice(ids, i, i+places) })
	assert.Equal(t, windows, during)
	r.sentOnce(t, backlogAddresses(fixtures.BroadcastSendingID, 30))
	state := r.env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastSendingID).SendState
	assert.Equal(t, sendstate.Sent, state)
}

// Jobs that end at once count the places one after the other, so none queues a Recipient the other
// did.
func TestJobsThatEndAtOnceQueueNoRecipientTwice(t *testing.T) {
	r := newQueueRun(t, testhelper.Committed())
	ids := backlogOf(t, r.env, fixtures.BroadcastSendingID, 24)
	ctx := t.Context()
	concurrently := func(n int, f func(i int)) {
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() { f(i) })
		}
		wg.Wait()
	}

	concurrently(8, func(int) {
		// test writes: top-ups that meet are what is under test
		assert.NoError(t, r.del.TopUp(ctx, r.env.Unscoped))
	})
	first := liveJobs(t, r.env)
	firstRecipients := recipientsOfJobs(t, first)
	require.ElementsMatch(t, ids[:places], firstRecipients)

	s := r.env.DB.Scoped(fixtures.AcmeID)
	concurrently(len(first), func(i int) {
		// test writes: attempts that end together are what is under test
		out := r.del.DeliverRecipient(ctx, s, argsOfJob(t, first[i]), jobrun.Attempt{Number: 1, Limit: broadcasts.RecipientAttempts})
		assert.NoError(t, out.Err)
	})

	all := ever(t, r.env)
	assert.ElementsMatch(t, ids[:2*places], all, "one job for a Recipient, and each place a send gave up is taken once")
	r.sentOnce(t, backlogAddresses(fixtures.BroadcastSendingID, places))
}

// A process that dies between a send and the refill leaves a job that never ends. Its Recipient is
// decided, so it holds no place, and the top-up fills it. Rescued, the job sends nothing again.
func TestALostRefillIsToppedUpAndSendsNoOneTwice(t *testing.T) {
	r := newQueueRun(t)
	ids := backlogOf(t, r.env, fixtures.BroadcastSendingID, 10)
	r.topUp(t)
	// test writes: the send without the refill is the crash under test
	err := r.del.SendRecipient(t.Context(), r.env.DB.Scoped(fixtures.AcmeID), ids[0])
	require.NoError(t, err)

	r.topUp(t)

	live := queued(t, r.env)
	assert.ElementsMatch(t, ids[:places+1], live, "the dead job and a full set of places")
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)
	r.sentOnce(t, backlogAddresses(fixtures.BroadcastSendingID, 10))
}

// A process that dies during a send leaves its job running. It holds its place no longer than a job
// may run.
func TestAJobRunningLongerThanAJobMayHoldsNoPlace(t *testing.T) {
	r := newQueueRun(t)
	ids := backlogOf(t, r.env, fixtures.BroadcastSendingID, 12)
	r.topUp(t)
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
	ids := backlogOf(t, r.env, fixtures.BroadcastSendingID, 10)
	r.topUp(t)
	// test writes: the Cancel midway is the operation under test
	_, err := testhelper.Module[*broadcasts.Module](r.env).Cancel(t.Context(), r.env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastSendingID)
	require.NoError(t, err)

	r.topUp(t)
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)

	assert.Empty(t, r.box.recipients())
	all := ever(t, r.env)
	assert.ElementsMatch(t, ids[:places], all)
}

// A held Broadcast queues nothing more, and once the Hold lifts every Recipient is sent to once.
func TestAHeldBroadcastQueuesNothingUntilItLiftsAndThenSendsEveryoneOnce(t *testing.T) {
	r := newQueueRun(t)
	backlogOf(t, r.env, fixtures.BroadcastSendingID, 10)
	r.topUp(t)
	suspender := testhelper.Module[*suspension.Suspender](r.env)
	// test writes: the Hold and its lift are the operations under test
	_, err := suspender.Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "abuse report"})
	require.NoError(t, err)

	held := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.ErrorIs(t, held, testhelper.ErrBroadcastWaits)
	before := ever(t, r.env)
	r.topUp(t)
	after := ever(t, r.env)
	assert.Equal(t, before, after, "a held Broadcast gets no job")
	assert.Empty(t, r.box.recipients())

	// test writes: the lift of the Hold is the operation under test
	_, err = suspender.Unsuspend(t.Context(), fixtures.AcmeID, suspension.System)
	require.NoError(t, err)
	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.mod)
	require.NoError(t, delivered)

	r.sentOnce(t, backlogAddresses(fixtures.BroadcastSendingID, 10))
}

// Broadcasts of one account take turns, so a short one is not held up behind a large one; one
// through another account has places of its own.
func TestALargeBroadcastHoldsUpNoOther(t *testing.T) {
	cases := []struct {
		name string
		// onto sends the other Broadcast through its account.
		onto func(*ent.BroadcastUpdateOne) *ent.BroadcastUpdateOne
		// next is what gives the other Broadcast its place.
		next func(t *testing.T, r *queueRun)
	}{
		{
			name: "through the same account",
			onto: (*ent.BroadcastUpdateOne).ClearIntegrationID,
			next: func(t *testing.T, r *queueRun) {
				t.Helper()
				first := argsOfJob(t, liveJobs(t, r.env)[0])
				// test writes: one attempt, whose place the refill gives away
				out := r.del.DeliverRecipient(t.Context(), r.env.DB.Scoped(fixtures.AcmeID), first, jobrun.Attempt{Number: 1, Limit: broadcasts.RecipientAttempts})
				require.NoError(t, out.Err)
			},
		},
		{
			name: "through another account",
			onto: func(u *ent.BroadcastUpdateOne) *ent.BroadcastUpdateOne {
				return u.SetIntegrationID(fixtures.IntegrationAcmeSesNoAdapterID)
			},
			next: func(t *testing.T, r *queueRun) { t.Helper(); r.topUp(t) },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newQueueRun(t)
			backlogOf(t, r.env, fixtures.BroadcastSendingID, 20)
			r.topUp(t)
			other := int64(fixtures.BroadcastScheduledID)
			// test writes: a second Broadcast that sends beside the first is the case under test
			err := c.onto(r.env.Unscoped.Broadcast.UpdateOneID(other).SetSendState(sendstate.Sending)).Exec(t.Context())
			require.NoError(t, err)
			short := backlogOf(t, r.env, other, 1)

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
	// test writes: the fixture's Recipients stand in the backlog, as a plan leaves them
	require.NoError(t, env.Unscoped.BroadcastRecipient.Update().Where(broadcastrecipient.BroadcastID(id)).SetQueueAt(c.Now()).Exec(ctx))
	// test writes: the top-up is the operation under test
	require.NoError(t, del.TopUp(ctx, env.Unscoped))
	delivered := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.NoError(t, delivered)

	waiting := env.Unscoped.BroadcastRecipient.GetX(ctx, dot.ID)
	require.NotNil(t, waiting.DeferredUntil)
	require.NotNil(t, waiting.QueueAt)
	assert.Equal(t, *waiting.DeferredUntil, *waiting.QueueAt)
	live := queued(t, env)
	assert.Empty(t, live, "no job waits with it")

	c.Set(*waiting.QueueAt)
	// test writes: the top-up is the operation under test
	require.NoError(t, del.TopUp(ctx, env.Unscoped))
	again := queued(t, env)
	require.Equal(t, []int64{dot.ID}, again)
	sent := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.NoError(t, sent)

	texted := lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactJcWindowAdaPhone, fixtures.ContactJcWindowDotPhone}, texted)
	state := env.Unscoped.Broadcast.GetX(ctx, id).SendState
	assert.Equal(t, sendstate.Sent, state)
}
