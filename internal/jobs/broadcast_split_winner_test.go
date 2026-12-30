package jobs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// messagesOf are the messages of the test share sent the Variant, oldest first.
func (r *splitRun) messagesOf(variantID int64) []int64 {
	return r.env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.HasBroadcastRecipientWith(broadcastrecipient.VariantID(variantID), broadcastrecipient.InTest(true))).
		Order(outboundmessage.ByID()).IDsX(r.t.Context())
}

// click records a person's click on each of the messages.
func (r *splitRun) click(messageIDs []int64) {
	r.t.Helper()
	for _, id := range messageIDs {
		recordClick(r.t, r.env, id)
	}
	r.env.PerformEnqueuedJobs(r.t, jobs.MessageObservationArgs{})
}

// endWindow moves the clock to the end of the window and works the pick, which waited for it, and
// what it releases.
func (r *splitRun) endWindow() {
	r.t.Helper()
	r.pickAt(*r.row().TestEndsAt)
	r.deliver()
}

// pickAt works at the time at the pick queued for the window's end.
func (r *splitRun) pickAt(at time.Time) {
	r.t.Helper()
	args := broadcasts.PickWinnerArgs{WorkspaceID: fixtures.DuetID, BroadcastID: r.broadcast}
	r.env.EnqueueScheduledJob(r.t, args, *r.row().TestEndsAt)
	r.clock.Set(at)
	r.env.RunScheduledJobs(r.t, args)
	r.env.PerformEnqueuedJobs(r.t, args)
}

func (r *splitRun) report() *siteapi.SiteEmailBroadcastResource {
	r.t.Helper()
	got, err := r.site.SiteEmailBroadcastsGet(r.t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: duet, BroadcastID: testhelper.EID[siteapi.EntityID](r.broadcast)})
	require.NoError(r.t, err)
	return got
}

func winner(variantID int64) siteapi.NilEntityID {
	return siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](variantID))
}

func verdict(v siteapi.WinnerVerdict) siteapi.NilWinnerVerdict { return siteapi.NewNilWinnerVerdict(v) }

// At the window's end the Variant with the higher click rate is the Winner, significantly so when
// none of the other's messages was clicked, and the rest are sent its content.
func TestTheVariantClickedMoreWinsAtTheTestsEnd(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTestingBID)[:7])
	during := r.report()

	r.endWindow()

	after := r.report()
	external := r.env.ExternalWithToken(t, r.env.ScopedBearerFor(t, fixtures.DuetID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite))
	api, apiErr := external.EmailBroadcastsGet(t.Context(), externalapi.EmailBroadcastsGetParams{BroadcastID: testhelper.EID[externalapi.EntityID](r.broadcast)})
	require.NoError(t, apiErr)
	assert.Equal(t, externalapi.NewNilWinnerVerdict(externalapi.WinnerVerdictSignificant), api.Response.WinnerVerdict)
	assert.False(t, api.Response.TestEndsAt.Null)
	assert.True(t, during.WinnerVerdict.Null, "no word on significance while the test runs")
	assert.True(t, during.WinnerVariantID.Null)
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetTestingBID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictSignificant), after.WinnerVerdict)
	assert.ElementsMatch(t, r.emails(r.recipients(false)), r.box.recipients())
	assert.Equal(t, []string{"B"}, subjects(r.box.sent()))
	assert.Equal(t, sendstate.Sent, r.row().SendState)
}

// The window is not over until the clock says so: a job that comes early waits.
func TestThePickWaitsForTheWindowsEnd(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)

	r.pickAt(r.row().TestEndsAt.Add(-time.Minute))

	early := r.report()
	waiting := r.env.JobSchedules(t, broadcasts.PickWinnerArgs{}.Kind())
	assert.True(t, early.WinnerVariantID.Null)
	assert.NotEmpty(t, waiting, "it still waits")
}

// A difference below 95% confidence names no winner: the leader goes to the rest all the same.
func TestALeadBelowTheConfidenceIsNoSignificantWinner(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTestingAID)[:2])
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTestingBID)[:3])

	r.endWindow()

	after := r.report()
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetTestingBID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictNoSignificantWinner), after.WinnerVerdict)
	assert.Equal(t, sendstate.Sent, r.row().SendState)
}

// The verdict is read once: clicks after the test's end move the figures and not what was said.
func TestAClickAfterTheTestsEndMovesTheFiguresAndNotTheVerdict(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetWholeID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetWholeBID)[:10])
	r.endWindow()
	ended := r.report()

	r.click(r.messagesOf(fixtures.BroadcastVariantDuetWholeAID))

	later := r.report()
	assert.InDelta(t, 0, ended.Stats.Variants[0].ClickRate, 1e-9)
	assert.InDelta(t, 1, later.Stats.Variants[0].ClickRate, 1e-9)
	assert.InDelta(t, 0.5, later.Stats.Variants[1].ClickRate, 1e-9)
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetWholeBID), later.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictSignificant), later.WinnerVerdict)
}

// A pick by hand before the end is final: the automatic pick does nothing, and the report says it was
// picked by hand and nothing of significance.
func TestAPickByHandMakesThePickAtTheEndDoNothing(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTestingBID))
	_, err := r.pick(fixtures.BroadcastVariantDuetTestingAID)
	require.NoError(t, err)

	r.endWindow()

	after := r.report()
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetTestingAID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictPickedByHand), after.WinnerVerdict)
}

// A test share of 100 percent has no rest: the report marks the Winner of a sent Broadcast.
func TestAWholeAudienceTestMarksItsWinner(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetWholeID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetWholeBID)[:10])

	r.endWindow()

	after := r.report()
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetWholeBID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictSignificant), after.WinnerVerdict)
	assert.Empty(t, r.box.recipients(), "nobody is sent twice")
}

// A message whose tracking was withdrawn (ADR 0120) is in neither the numerator nor the denominator:
// B leads on all its messages, eight of ten clicked, and A on those that are still tracked, four of six.
func TestAWithdrawnMessageCountsOnNeitherSideOfTheClickRate(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetWithdrawnID)

	r.endWindow()

	after := r.report()
	assert.InDelta(t, 4.0/6, after.Stats.Variants[0].ClickRate, 1e-6)
	assert.Zero(t, after.Stats.Variants[1].ClickRate)
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetWithdrawnAID), after.WinnerVariantID)
}

// With three Variants, a leader well ahead of the last and close to the second is no significant
// winner: it is compared with the runner-up alone.
func TestALeaderCloseToTheSecondIsNoSignificantWinnerWhateverTheThirdDid(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTrioID)
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTrioAID)[:8])
	r.click(r.messagesOf(fixtures.BroadcastVariantDuetTrioBID)[:6])

	r.endWindow()

	after := r.report()
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetTrioAID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictNoSignificantWinner), after.WinnerVerdict)
}

// orderOf records the Contact's Order Completed, occurred now on the clock, and credits it.
func (r *splitRun) orderOf(messageID int64, total float64) {
	r.t.Helper()
	msg := r.env.Unscoped.OutboundMessage.GetX(r.t.Context(), messageID)
	publishEvent(r.t, r.env, &events.CollectedEvent{
		WorkspaceID: fixtures.DuetID, ContactID: lo.FromPtr(msg.ContactID), SubjectID: "buyer", Action: orders.ActionCompleted,
		Properties: map[string]any{"order_id": fmt.Sprintf("SPLIT-%d", messageID), "total": total, "currency": "USD"},
		OccurredAt: r.clock.Now(),
	})
	r.env.PerformEnqueuedJobs(r.t, jobs.OrderEventArgs{})
}

// On revenue per recipient an Order credited to a Variant's click within the Attribution window, a day
// in Duet, moves its metric, and one placed after it closed does not, however large.
func TestTheVariantThatEarnedMoreWinsOnRevenuePerRecipient(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetRevenueID)
	a, b := r.messagesOf(fixtures.BroadcastVariantDuetRevenueAID), r.messagesOf(fixtures.BroadcastVariantDuetRevenueBID)
	r.click(a[:1])
	r.click(b[:10])
	for _, id := range b[:10] {
		r.orderOf(id, 10)
	}
	r.clock.Advance(48 * time.Hour)
	r.orderOf(a[0], 1_000_000)

	r.endWindow()

	after := r.report()
	assert.Zero(t, after.Stats.Variants[0].Revenue.Orders)
	assert.InDelta(t, 5.0, after.Stats.Variants[1].RevenuePerRecipient.Value.Value, 1e-9, "ten Orders of 10 over 20 messages")
	assert.Equal(t, winner(fixtures.BroadcastVariantDuetRevenueBID), after.WinnerVariantID)
	assert.Equal(t, verdict(siteapi.WinnerVerdictSignificant), after.WinnerVerdict)
}

// A Hold does not move the pick: the Winner is picked at the window's end and the rest wait for the
// Hold to lift.
func TestAHoldDoesNotMoveThePick(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetHeldID)

	r.endWindow()

	after := r.report()
	assert.False(t, after.WinnerVariantID.Null)
	assert.Empty(t, r.box.recipients(), "the rest wait")
	assert.Equal(t, sendstate.Sending, r.row().SendState)
}
