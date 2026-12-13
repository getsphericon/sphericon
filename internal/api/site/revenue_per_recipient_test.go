package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient of a Broadcast (ADR 0191): its attributed revenue over its tracked messages.
// Pennant's SMS offers went to its four texters, Ada, Bea, Cyd and Dot, each a Short tracked link; a
// texter followed hers, the shop reported her Order, and the Broadcast's single read shows the figure;
// no list carries it. The Attribution window is 5 days, as it is until a Workspace sets it. The sent
// offers, their clicks and Orders are fixture rows (the Pennant Broadcasts); a test that checks what a
// write does to the figure makes that write.

const attributionWindow = 5 * 24 * time.Hour

// sendLacunaOffer sends Lacuna's SMS offer through its Twilio account and returns the times just
// before and just after its texts went out.
func sendLacunaOffer(t *testing.T, env *testhelper.TestEnv) (before, after time.Time) {
	t.Helper()
	env.LacunaTwilio(t)
	before = time.Now()
	// test writes: the Broadcast's send is the step that places the texts the revenue per recipient is read over
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	after = time.Now()
	return before, after
}

// pennantFigures reads one of Pennant's or PennantBare's SMS Broadcasts' figures on SMS's own read.
func pennantFigures(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) siteapi.SiteSmsBroadcastFigures {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
	report, err := pia.SiteSmsBroadcastsGet(t.Context(), siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return report.Stats
}

// pennantPerRecipient reads a Pennant SMS Broadcast's Revenue per recipient on SMS's own read.
func pennantPerRecipient(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.RevenuePerRecipient {
	t.Helper()
	return pennantFigures(t, env, fixtures.PennantID, id).RevenuePerRecipient
}

// pennantTextsWentOut is when the texts of the Pennant Broadcasts were sent: the fixtures say 6 hours
// before they load.
func pennantTextsWentOut(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Add(-6 * time.Hour)
}

// shopOrder is an order Event's properties in a currency, with its total as the shop sends it.
func shopOrder(id, total, currency string) map[string]string {
	return map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"` + currency + `"`}
}

// refuseLacunaTracking records a refusal of tracking by the texter's number through /api, and works
// the reach-back it starts.
func refuseLacunaTracking(t *testing.T, env *testhelper.TestEnv, phone string) {
	t.Helper()
	refuseTracking(t, env, fixtures.LacunaID, phone)
}

// refuseTracking is refuseLacunaTracking in another Workspace.
func refuseTracking(t *testing.T, env *testhelper.TestEnv, workspaceID int64, phone string) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeContactsWrite))
	// test writes: the refusal of tracking is the write whose reach-back the callers assert: its texts count on neither side of the figure
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelSMS, Destination: phone, State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// Bea's Order of 20.00 over the offer's four tracked texts is 500 cents per recipient, and the credit
// closes 5 days after the last text went out.
func TestABroadcastsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantOfferID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Value)
	require.False(t, got.CreditClosesAt.Null)
	// The contract's timestamp is to the second.
	assert.Equal(t, pennantTextsWentOut(env).Add(attributionWindow).Truncate(time.Second).UTC(), time.Time(got.CreditClosesAt.Value).UTC())
}

// Bea's 20.00 less a refund of 5.00 is 15.00 over four, 375 cents; Ada's Order in EUR counts in no
// sum.
func TestARefundLowersTheRevenuePerRecipientAndAnotherCurrencyCountsInNoSide(t *testing.T) {
	env := testhelper.Setup(t)

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantRefundedID)

	assert.EqualValues(t, 1500, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(375), got.Value)
}

// Cyd's text went out untracked; Bea refuses after her Order, which withdraws her text's tracking and
// takes the credit of its click. Neither text counts on either side: nothing over Ada's and Dot's two.
func TestAnUntrackedOrWithdrawnMessageCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	credited := pennantPerRecipient(t, env, fixtures.BroadcastPennantOneUntrackedID)

	refuseTracking(t, env, fixtures.PennantID, fixtures.ContactPennantBeaPhone)

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantOneUntrackedID)
	assert.EqualValues(t, 2000, credited.Amount, "Bea's Order was credited through her click")
	assert.EqualValues(t, 3, credited.TrackedMessages, "Cyd's untracked text is not in it")
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(0), got.Value)
}

// PennantBare has no Order, so no Reporting currency: no value, however many texts are tracked.
func TestWithoutAReportingCurrencyARevenuePerRecipientHasNoValue(t *testing.T) {
	env := testhelper.Setup(t)

	pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
	report, err := pia.SiteSmsBroadcastsGet(t.Context(), siteapi.SiteSmsBroadcastsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.PennantBareID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastPennantBareOfferID)})
	require.NoError(t, err)
	got := report.Stats.RevenuePerRecipient

	assert.True(t, got.ReportingCurrency.Null)
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.True(t, got.Value.Null)
}

// Pennant's untracked offer was sent with link tracking off: no text is tracked, so it has no value and
// no credit to close, though the Workspace has a Reporting currency.
func TestAnSMSBroadcastSentWithLinkTrackingOffHasNoRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantUntrackedID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency, "the first Order set it")
	assert.Zero(t, got.TrackedMessages)
	assert.True(t, got.Value.Null)
	assert.True(t, got.CreditClosesAt.Null)
}

// Ada and Dot granted the tracking of Pennant's texts; Ada and Bea followed their links and ordered.
// Pennant then turns its default to dont_track, which withdraws Bea's and Cyd's texts and deletes
// nothing (ADR 0120): Bea's credit leaves the figure with her text, Ada's 30.00 over Ada's and Dot's
// two texts, while the Broadcast's revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfBothSidesAndKeepsTheRevenue(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the default turned off is the withdrawal under test: the credited text leaves both sides of the figure
	env.TurnTrackingDefaultOff(t, fixtures.PennantOwnerPiaEmail, fixtures.PennantID)

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantTwoOrdersID)
	revenue := pennantFigures(t, env, fixtures.PennantID, fixtures.BroadcastPennantTwoOrdersID).Revenue
	assert.EqualValues(t, 3000, got.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Value)
	assert.EqualValues(t, 2, revenue.Orders, "the revenue keeps Bea's Order")
	assert.EqualValues(t, 5000, revenue.Amount)
}

// Bea's later Order, inside the window of her kept click, is credited to nothing, since a click of
// a withdrawn text earns no credit: the figure reads as it did after the withdrawal.
func TestAWithdrawnTextsClickCreditsNoLaterOrder(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the default turned off is the withdrawal after which the later Order must be credited to nothing
	env.TurnTrackingDefaultOff(t, fixtures.PennantOwnerPiaEmail, fixtures.PennantID)
	withdrawn := pennantPerRecipient(t, env, fixtures.BroadcastPennantTwoOrdersID)
	require.EqualValues(t, 2, withdrawn.TrackedMessages, "the default withdrew Bea's and Cyd's texts")

	// test writes: Bea's later Order is the event under test: the click of her withdrawn text must earn it no credit
	env.ShopOrder(t, fixtures.PennantID, fixtures.ContactPennantBeaPhone, "Order Completed", shopOrder("B-2", "15.00", "USD"))

	got := pennantPerRecipient(t, env, fixtures.BroadcastPennantTwoOrdersID)
	revenue := pennantFigures(t, env, fixtures.PennantID, fixtures.BroadcastPennantTwoOrdersID).Revenue
	assert.Equal(t, withdrawn, got)
	assert.EqualValues(t, 2, revenue.Orders, "Bea's later Order is credited to nothing")
	assert.EqualValues(t, 5000, revenue.Amount)
}
