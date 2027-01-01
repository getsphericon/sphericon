package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Revenue per recipient of a Broadcast (ADR 0191): its attributed revenue over its tracked messages.
// Pennant's SMS offers went to its four texters, Ada, Bea, Cyd and Dot, each a Short tracked link; a
// texter followed hers, the shop reported her Order, and the Broadcast's single read shows the figure;
// no list carries it. The Attribution window is 5 days, as it is until a Workspace sets it. The sent
// offers, their clicks and Orders are fixture rows (the Pennant Broadcasts).

const attributionWindow = 5 * 24 * time.Hour

// shopOrder is an order Event's properties in a currency, with its total as the shop sends it.
func shopOrder(id, total, currency string) map[string]string {
	return map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"` + currency + `"`}
}

// Pennant's Broadcasts, each of four texts and an Order of 20.00 that followed Bea's: refunded by 5.00, where Ada's Order in
// EUR counts in no sum; with Cyd's text sent untracked, which counts on neither side; and sent with link tracking off, where
// nothing is tracked, so there is no value though the Workspace has a Reporting currency. PennantBare has no Order, so no
// Reporting currency and no value, however many texts are tracked.
func TestABroadcastsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	usd := siteapi.NewNilCurrencyCode("USD")
	noValue := siteapi.NilFloat64{Null: true}
	for name, tc := range map[string]struct {
		workspace, broadcast int64
		currency             siteapi.NilCurrencyCode
		amount               siteapi.MoneyAmount
		tracked              int32
		value                siteapi.NilFloat64
	}{
		"every text tracked":         {fixtures.PennantID, fixtures.BroadcastPennantOfferID, usd, "20.00", 4, siteapi.NewNilFloat64(5)},
		"a refund lowers it":         {fixtures.PennantID, fixtures.BroadcastPennantRefundedID, usd, "15.00", 4, siteapi.NewNilFloat64(3.75)},
		"a text sent untracked":      {fixtures.PennantID, fixtures.BroadcastPennantOneUntrackedID, usd, "20.00", 3, siteapi.NewNilFloat64(20.0 / 3)},
		"link tracking off":          {fixtures.PennantID, fixtures.BroadcastPennantUntrackedID, usd, "0.00", 0, noValue},
		"without Reporting currency": {fixtures.PennantBareID, fixtures.BroadcastPennantBareOfferID, siteapi.NilCurrencyCode{Null: true}, "0", 4, noValue},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
			params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(tc.workspace), BroadcastID: eid(tc.broadcast)}

			broadcast, err := pia.SiteSMSBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			figure := broadcast.Stats.RevenuePerRecipient
			assert.Equal(t, tc.currency, figure.ReportingCurrency)
			assert.Equal(t, tc.amount, figure.Amount)
			assert.Equal(t, tc.tracked, figure.TrackedMessages)
			assert.Equal(t, tc.value, figure.Value)
			assert.Equal(t, tc.tracked == 0, figure.CreditClosesAt.Null, "nothing tracked, no credit to close")
		})
	}
}

// The credit closes 5 days after the last text went out, and the fixtures say that was 6 hours before they load.
func TestTheCreditOfABroadcastClosesAWindowAfterItsLastText(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.PennantID), BroadcastID: eid(fixtures.BroadcastPennantOfferID)}

	broadcast, err := pia.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	// The contract's timestamp is to the second.
	closes := env.FixturesNow().Add(-6 * time.Hour).Add(attributionWindow).Truncate(time.Second).UTC()
	assert.Equal(t, closes, time.Time(broadcast.Stats.RevenuePerRecipient.CreditClosesAt.Value).UTC())
}

// Bea refuses tracking after her Order, which withdraws her text's tracking and takes the credit of its click: with Cyd's
// untracked text, that leaves nothing over Ada's and Dot's two.
func TestAWithdrawnMessageCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: a sequence under test, the refusal of tracking after the Order was credited.
	err := testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(t.Context(), env.DB.Scoped(fixtures.PennantID),
		trackingwithdrawal.Refusal{Channel: channels.SMS, Destination: fixtures.ContactPennantBeaPhone})
	require.NoError(t, err)
	pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.PennantID), BroadcastID: eid(fixtures.BroadcastPennantOneUntrackedID)}

	broadcast, err := pia.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	figure := broadcast.Stats.RevenuePerRecipient
	assert.Equal(t, siteapi.MoneyAmount("0.00"), figure.Amount)
	assert.Equal(t, int32(2), figure.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(0), figure.Value)
}

// Ada and Dot granted the tracking of Pennant's texts; Ada and Bea followed their links and ordered.
// Pennant then turns its default to dont_track, which withdraws Bea's and Cyd's texts and deletes
// nothing (ADR 0120): Bea's credit leaves the figure with her text, Ada's 30.00 over Ada's and Dot's
// two texts, while the Broadcast's revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfBothSidesAndKeepsTheRevenue(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: a sequence under test, the withdrawal that a default turned off starts, after the Orders were credited.
	_, err := testhelper.Module[*trackingwithdrawal.UseCase](env).WithdrawUngranted(t.Context(), env.DB.Scoped(fixtures.PennantID),
		trackingwithdrawal.Ungranted{Before: env.FixturesNow(), Limit: 100, Batches: 1})
	require.NoError(t, err)
	pia := env.SiteActor(t, fixtures.PennantOwnerPiaEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.PennantID), BroadcastID: eid(fixtures.BroadcastPennantTwoOrdersID)}

	broadcast, err := pia.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	figure, revenue := broadcast.Stats.RevenuePerRecipient, broadcast.Stats.Revenue
	assert.Equal(t, siteapi.MoneyAmount("30.00"), figure.Amount, "Bea's credit counts no more")
	assert.Equal(t, int32(2), figure.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(15), figure.Value)
	assert.Equal(t, int32(2), revenue.Orders, "the revenue keeps Bea's Order")
	assert.Equal(t, siteapi.MoneyAmount("50.00"), revenue.Amount)
}
