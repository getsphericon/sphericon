package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

// Revenue per recipient of a Broadcast (ADR 0191): its attributed revenue over its tracked messages.
// Lacuna's SMS offer goes to its four texters, Ada, Bea, Cyd and Dot, each a Short tracked link; a
// texter follows hers, the shop reports her Order through /api, and the Broadcast's report and list
// read the figure. The Attribution window is 5 days, as it is until a Workspace sets it.

const attributionWindow = 5 * 24 * time.Hour

// sendLacunaOffer sends Lacuna's SMS offer through its Twilio account and returns the times just
// before and just after its texts went out.
func sendLacunaOffer(t *testing.T, env *testhelper.TestEnv) (before, after time.Time) {
	t.Helper()
	env.LacunaTwilio(t)
	before = time.Now()
	require.NoError(t, env.SendBroadcastThrough(t, env.OutboundModule(), fixtures.BroadcastLacunaSmsOfferID))
	after = time.Now()
	return before, after
}

// lacunaPerRecipient reads a Lacuna Broadcast's Revenue per recipient on its report, and asserts the
// list shows the same.
func lacunaPerRecipient(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.RevenuePerRecipient {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	report, err := lena.SiteBroadcastsGet(t.Context(), siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.LacunaPublicID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
	list, err := lena.SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{WorkspaceId: fixtures.LacunaPublicID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	listed := broadcastListed(t, list.Items, id)
	assert.Equal(t, report.Stats.RevenuePerRecipient, listed.Stats.RevenuePerRecipient, "the list shows the report's figure")
	return report.Stats.RevenuePerRecipient
}

func broadcastListed(t *testing.T, items []siteapi.SiteBroadcastResource, id int64) siteapi.SiteBroadcastResource {
	t.Helper()
	for i := range items {
		if int64(items[i].ID) == id {
			return items[i]
		}
	}
	require.FailNow(t, "broadcast not listed")
	return siteapi.SiteBroadcastResource{}
}

// shopOrder is an order Event's properties in a currency, with its total as the shop sends it.
func shopOrder(id, total, currency string) map[string]string {
	return map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"` + currency + `"`}
}

// refuseLacunaTracking records a refusal of tracking by the texter's number through /api, and works
// the reach-back it starts.
func refuseLacunaTracking(t *testing.T, env *testhelper.TestEnv, phone string) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsWrite))
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelSMS, Destination: phone, State: externalapi.EngagementTrackingStateDenied,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// Bea's Order of 20.00 over the offer's four tracked texts is 500 cents per recipient, and the credit
// closes 5 days after the last text went out.
func TestABroadcastsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	before, after := sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Value)
	require.False(t, got.CreditClosesAt.Null)
	// The contract's timestamp is to the second.
	assert.WithinRange(t, time.Time(got.CreditClosesAt.Value), before.Truncate(time.Second).Add(attributionWindow), after.Add(attributionWindow))
}

// Bea's 20.00 less a refund of 5.00 is 15.00 over four, 375 cents; Ada's Order in EUR counts in no
// sum.
func TestARefundLowersTheRevenuePerRecipientAndAnotherCurrencyCountsInNoSide(t *testing.T) {
	env := testhelper.Setup(t)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "EUR"))

	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Refunded", shopOrder("B-1", "5.00", "USD"))

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	assert.EqualValues(t, 1500, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(375), got.Value)
}

// Cyd refused tracking before the offer, so her text went out untracked; Bea refuses after her Order,
// which withdraws her text's tracking and takes the credit of its click. Neither text counts on either
// side: nothing over Ada's and Dot's two.
func TestAnUntrackedOrWithdrawnMessageCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	refuseLacunaTracking(t, env, fixtures.ContactLacunaCydPhone)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	credited := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)

	refuseLacunaTracking(t, env, fixtures.ContactLacunaBeaPhone)

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	assert.EqualValues(t, 2000, credited.Amount, "Bea's Order was credited through her click")
	assert.EqualValues(t, 3, credited.TrackedMessages, "Cyd's untracked text is not in it")
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(0), got.Value)
}

// Lacuna has no Order yet, so no Reporting currency: no value, however many texts are tracked.
func TestWithoutAReportingCurrencyARevenuePerRecipientHasNoValue(t *testing.T) {
	env := testhelper.Setup(t)
	sendLacunaOffer(t, env)

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)

	assert.True(t, got.ReportingCurrency.Null)
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.True(t, got.Value.Null)
}

// Lacuna's untracked offer is sent with link tracking off: no text is tracked, so it has no value and
// no credit to close, though the Workspace has a Reporting currency.
func TestAnSMSBroadcastSentWithLinkTrackingOffHasNoRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("U-1", "20.00", "USD"))
	require.NoError(t, env.SendBroadcastThrough(t, env.OutboundModule(), fixtures.BroadcastLacunaSmsUntrackedID))

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsUntrackedID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency, "the first Order set it")
	assert.Zero(t, got.TrackedMessages)
	assert.True(t, got.Value.Null)
	assert.True(t, got.CreditClosesAt.Null)
}

// Message retention freezes the sent offer and deletes its texts (ADR 0143): the figure reads the
// same, its tracked messages and the close of its credit kept.
func TestAFrozenBroadcastKeepsItsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	fresh := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)

	later := time.Now().Add(500 * 24 * time.Hour)
	retention := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), 400*24*time.Hour,
		messageretention.Batch, func() time.Time { return later })
	pruned, err := retention.Prune(t.Context(), fixtures.LacunaID, messageretention.Budget)
	require.NoError(t, err)

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	assert.Positive(t, pruned.Broadcast, "the texts are gone")
	assert.Equal(t, fresh, got)
}

// Ada and Dot granted the tracking of Lacuna's texts; Ada and Bea follow their links and order.
// Lacuna then turns its default to dont_track, which withdraws Bea's and Cyd's texts and deletes
// nothing (ADR 0120): Bea's credit leaves the figure with her text, Ada's 30.00 over Ada's and Dot's
// two texts, while the Broadcast's revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfBothSidesAndKeepsTheRevenue(t *testing.T) {
	env := testhelper.Setup(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))

	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaPublicID)

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	revenue := broadcastRevenue(t, env.SiteActor(t, fixtures.LacunaOwnerLenaEmail), fixtures.LacunaPublicID, fixtures.BroadcastLacunaSmsOfferID)
	assert.EqualValues(t, 3000, got.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Value)
	assert.EqualValues(t, 2, revenue.Orders, "the revenue keeps Bea's Order")
	assert.EqualValues(t, 5000, revenue.Amount)
}

// Message retention then freezes the offer and deletes its texts (ADR 0143): the figure reads as it
// did after the withdrawal, and Bea's later Order, inside the window of her kept click, is credited
// to nothing, since a click of a withdrawn text earns no credit, its text gone or not.
func TestAWithdrawnTextsKeptClickCreditsNoOrderOnceTheTextIsPruned(t *testing.T) {
	env := testhelper.Setup(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaPublicID)
	withdrawn := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	later := time.Now().Add(500 * 24 * time.Hour)
	retention := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), 400*24*time.Hour,
		messageretention.Batch, func() time.Time { return later })
	pruned, err := retention.Prune(t.Context(), fixtures.LacunaID, messageretention.Budget)
	require.NoError(t, err)

	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-2", "15.00", "USD"))

	got := lacunaPerRecipient(t, env, fixtures.BroadcastLacunaSmsOfferID)
	revenue := broadcastRevenue(t, env.SiteActor(t, fixtures.LacunaOwnerLenaEmail), fixtures.LacunaPublicID, fixtures.BroadcastLacunaSmsOfferID)
	assert.Positive(t, pruned.Broadcast, "the texts are gone")
	assert.Equal(t, withdrawn, got)
	assert.EqualValues(t, 2, revenue.Orders, "Bea's later Order is credited to nothing")
	assert.EqualValues(t, 5000, revenue.Amount)
}
