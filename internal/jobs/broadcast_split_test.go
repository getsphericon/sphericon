package jobs_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// splitRun is one of Duet's Split tests (ADR 0152), of the subjects "A" and "B", on a clock that
// stands at the fixtures' now: its messages of the test share went out an hour before.
type splitRun struct {
	t         *testing.T
	env       *testhelper.TestEnv
	clock     *testhelper.Clock
	box       *mailbox
	mod       *outboundmessages.Module
	site      *siteapi.Client
	broadcast int64
}

var duet = testhelper.EID[siteapi.EntityID](fixtures.DuetID)

func duetTest(t *testing.T, broadcastID int64) *splitRun {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	box := newMailbox()
	return &splitRun{t: t, env: env, clock: clock, box: box, mod: newMod(env, resolvingTo(box.sender)),
		site: env.SiteActor(t, fixtures.DuetOwnerEmail), broadcast: broadcastID}
}

// deliver works the jobs queued since, as the workers do.
func (r *splitRun) deliver() {
	r.t.Helper()
	require.NoError(r.t, r.env.DeliverQueuedBroadcastsThrough(r.t, r.mod))
}

func (r *splitRun) pick(variantID int64) (*siteapi.SiteBroadcastSummary, error) {
	// test writes: the pick is the operation under test
	return r.site.SiteBroadcastsPickWinner(r.t.Context(), &siteapi.PickBroadcastWinnerInput{VariantID: testhelper.EID[siteapi.EntityID](variantID)},
		siteapi.SiteBroadcastsPickWinnerParams{WorkspaceID: duet, BroadcastID: testhelper.EID[siteapi.EntityID](r.broadcast)})
}

func (r *splitRun) row() *ent.Broadcast {
	return r.env.Unscoped.Broadcast.GetX(r.t.Context(), r.broadcast)
}

// recipients are the frozen rows, in the test share or in the rest.
func (r *splitRun) recipients(inTest bool) []*ent.BroadcastRecipient {
	return r.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(r.broadcast), broadcastrecipient.InTest(inTest)).
		Order(ent.Asc(broadcastrecipient.FieldID)).AllX(r.t.Context())
}

func (r *splitRun) emails(rows []*ent.BroadcastRecipient) []string {
	return lo.Map(rows, func(rec *ent.BroadcastRecipient, _ int) string {
		return r.env.Unscoped.Contact.GetX(r.t.Context(), rec.ContactID).Email.String()
	})
}

func assignments(rows []*ent.BroadcastRecipient) map[int64]int64 {
	return lo.SliceToMap(rows, func(rec *ent.BroadcastRecipient) (int64, int64) { return rec.ContactID, lo.FromPtr(rec.VariantID) })
}

// subjects are the distinct subjects of what was sent.
func subjects(sent []messaging.EmailMessage) []string {
	return lo.Uniq(lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.Subject }))
}

// Only the test share goes out; the rest wait, with no Variant, the Broadcast still sending and the
// end of the window stored. Planning again gives every Recipient the place it had.
func TestASplitTestSendsItsTestShareAndTheRestWait(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetDraftID)
	// test writes: the send of the test share is under test
	err := r.env.SendBroadcastThrough(t, r.mod, r.broadcast)
	require.NoError(t, err)
	test, rest := r.recipients(true), r.recipients(false)
	before := assignments(test)

	// test writes: a second plan of the sending Broadcast is what the stability is about
	r.env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: fixtures.DuetID, BroadcastID: r.broadcast})
	r.deliver()

	require.NotEmpty(t, test)
	require.NotEmpty(t, rest)
	assert.ElementsMatch(t, r.emails(test), r.box.recipients(), "the test share alone is sent")
	assert.Equal(t, before, assignments(r.recipients(true)))
	assert.Equal(t, assignments(rest), assignments(r.recipients(false)), "the rest have no Variant yet")
	assert.Equal(t, sendstate.Sending, r.row().SendState)
	assert.NotNil(t, r.row().TestEndsAt)
}

// A pick by hand releases the rest at once with the Winner's content, and is final.
func TestPickingTheWinnerSendsItToTheRestOnce(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)

	picked, err := r.pick(fixtures.BroadcastVariantDuetTestingBID)
	require.NoError(t, err)
	r.deliver()
	_, again := r.pick(fixtures.BroadcastVariantDuetTestingAID)

	assert.Equal(t, siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](fixtures.BroadcastVariantDuetTestingBID)), picked.WinnerVariantID)
	assert.ElementsMatch(t, r.emails(r.recipients(false)), r.box.recipients(), "the rest alone, each once")
	assert.Equal(t, []string{"B"}, subjects(r.box.sent()))
	assert.Equal(t, sendstate.Sent, r.row().SendState)
	testhelper.SiteRefusal(t, again, http.StatusConflict)
}

// A pick while a send of the test share waits out a Deferral queues the rest and leaves that one as it
// is: its own job, or its place in the backlog, comes when its wait is over.
func TestAPickLeavesTheTestShareStillToGoAsItIs(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetDeferredID)
	later := r.env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientDuetDeferredLaterID)

	_, err := r.pick(fixtures.BroadcastVariantDuetDeferredAID)
	require.NoError(t, err)
	r.env.PlanQueuedBroadcastsThrough(t, r.mod)

	queued := recipientsOfJobs(t, r.env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()))
	after := r.env.Unscoped.BroadcastRecipient.GetX(t.Context(), later.ID)
	assert.ElementsMatch(t, lo.Map(r.recipients(false), func(rec *ent.BroadcastRecipient, _ int) int64 { return rec.ID }), queued)
	assert.Nil(t, after.QueueAt)
	assert.Equal(t, later.DeferredUntil, after.DeferredUntil)
}

// Cancel during the test cancels the rest: no message is made for them, and they count as cancelled.
func TestCancellingDuringTheTestCancelsTheRest(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)

	// test writes: the cancel under test
	cancelled, err := r.site.SiteBroadcastsCancel(t.Context(), siteapi.SiteBroadcastsCancelParams{WorkspaceID: duet, BroadcastID: testhelper.EID[siteapi.EntityID](r.broadcast)})
	require.NoError(t, err)
	r.deliver()

	assert.Empty(t, r.box.recipients(), "no rest message is made")
	assert.EqualValues(t, 28, cancelled.Stats.SentCount)
	assert.EqualValues(t, 12, cancelled.Stats.CancelledCount, "the rest counts as cancelled")
	assert.Zero(t, cancelled.Stats.PendingCount)
}

// Someone who unsubscribes while the test runs is Skipped when the rest goes out.
func TestARecipientOfTheRestWhoUnsubscribedDuringTheTestIsSkipped(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	left := r.recipients(false)[0]
	address := r.emails([]*ent.BroadcastRecipient{left})[0]

	// test writes: the opt-out that lands during the test is under test
	err := r.site.SiteContactOptOutsCreate(t.Context(), &siteapi.ContactOptOutInput{Channel: siteapi.ChannelStateChannelEmail, SendingSource: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKind(sendingsource.Broadcasts().Kind())}},
		siteapi.SiteContactOptOutsCreateParams{WorkspaceID: duet, ContactID: testhelper.EID[siteapi.EntityID](left.ContactID)})
	require.NoError(t, err)
	_, err = r.pick(fixtures.BroadcastVariantDuetTestingAID)
	require.NoError(t, err)
	r.deliver()

	assert.NotContains(t, r.box.recipients(), address)
	assert.Equal(t, deliverystate.Skipped, r.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(left.ID)).OnlyX(t.Context()).DeliveryState)
}

// The test's window starts when the last message of the test share went out: the one a Deferral held
// back goes an hour after the other, and the window ends 4 hours after it.
func TestTheTestWindowStartsWhenTheLastMessageOfTheTestShareWentOut(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetDeferredID)

	require.NoError(t, deliverRecipient(t.Context(), r.env, r.mod, fixtures.BroadcastRecipientDuetDeferredLaterID))

	ends := r.row().TestEndsAt
	require.NotNil(t, ends)
	assert.WithinDuration(t, r.clock.Now().Add(4*time.Hour), *ends, time.Second, "4 hours on the click rate")
}
