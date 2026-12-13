package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient of an Automation's whole history (ADR 0191): its attributed revenue over its
// tracked messages. The shop reported a cart left by Cartwheel's texters, Ada, Bea, Cyd and Dot, and
// Cartwheel's cart Automations texted each of them a Short tracked link to it; a texter followed hers
// and the shop reported her Order. The Automation's report reads the figure; no list carries it. The
// texts, clicks and Orders are fixture rows (the Cartwheel Automations); a test that checks what a
// write does to the figure makes that write.

// textCarts has the shop report a cart left by each of the texters at phones, so the Automation
// that starts on action texts each of them, and returns the times just before and just after.
func textCarts(t *testing.T, env *testhelper.TestEnv, action string, phones ...string) (before, after time.Time) {
	t.Helper()
	before = time.Now()
	for _, phone := range phones {
		// test writes: the shop's cart event is what starts the Automation whose texts the callers follow, a click the click Event tests record
		env.ShopEvent(t, fixtures.LacunaID, phone, action)
	}
	return before, time.Now()
}

// cartwheelAutomationPerRecipient reads a Cartwheel Automation's Revenue per recipient on its report,
// and asserts that its amount is the report's revenue, as it is while no default withdrew a credited
// text.
func cartwheelAutomationPerRecipient(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.RevenuePerRecipient {
	t.Helper()
	figure, revenue := cartwheelAutomationFigures(t, env, fixtures.CartwheelID, id)
	assert.Equal(t, revenue.Amount, figure.Amount, "the amount is the Automation's revenue")
	return figure
}

// cartwheelAutomationFigures reads a Cartwheel Automation's Revenue per recipient and revenue on its
// report.
func cartwheelAutomationFigures(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) (siteapi.RevenuePerRecipient, siteapi.MessageRevenue) {
	t.Helper()
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	report, err := cleo.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), AutomationId: idStr(id)})
	require.NoError(t, err)
	return report.RevenuePerRecipient, report.Revenue
}

// cartTextsWentOut is when the texts of the Cartwheel Automations were sent: the fixtures say 6 hours
// before they load, unless an Automation says otherwise.
func cartTextsWentOut(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Add(-6 * time.Hour)
}

// Bea's Order of 20.00 over the four tracked texts of the cart Automation is 500 cents per
// recipient, and the credit closes 5 days after the last text went out.
func TestAnAutomationsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)

	got := cartwheelAutomationPerRecipient(t, env, fixtures.AutomationCartwheelCartID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Value)
	require.False(t, got.CreditClosesAt.Null)
	// The contract's timestamp is to the second.
	assert.Equal(t, cartTextsWentOut(env).Add(attributionWindow).Truncate(time.Second).UTC(), time.Time(got.CreditClosesAt.Value).UTC())
}

// Cyd's text went out untracked; Bea refuses after her Order, which withdraws her text's tracking and
// takes the credit of its click. Neither text counts on either side: nothing over Ada's and Dot's two.
func TestAnUntrackedOrWithdrawnAutomationTextCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	credited := cartwheelAutomationPerRecipient(t, env, fixtures.AutomationCartwheelCartOneUntrackedID)

	refuseTracking(t, env, fixtures.CartwheelID, fixtures.ContactCartwheelBeaPhone)

	got := cartwheelAutomationPerRecipient(t, env, fixtures.AutomationCartwheelCartOneUntrackedID)
	assert.EqualValues(t, 2000, credited.Amount, "Bea's Order was credited through her click")
	assert.EqualValues(t, 3, credited.TrackedMessages, "Cyd's untracked text is not in it")
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(0), got.Value)
}

// The untracked cart Automation's SMS Step sent with link tracking off: its texts went out, but none
// is tracked, so it has no value and no credit to close, though the Workspace has a Reporting
// currency.
func TestAnAutomationsTextsSentWithLinkTrackingOffHaveNoRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)

	got := cartwheelAutomationPerRecipient(t, env, fixtures.AutomationCartwheelCartUntrackedID)

	texts := env.DB.Scoped(fixtures.CartwheelID).OutboundMessage().Query().
		Where(outboundmessage.AutomationID(fixtures.AutomationCartwheelCartUntrackedID), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSent)).
		AllX(t.Context())
	texted := lo.Map(texts, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
	assert.ElementsMatch(t, []string{fixtures.ContactCartwheelAdaPhone, fixtures.ContactCartwheelBeaPhone}, texted, "the texts went out")
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency, "the first Order set it")
	assert.Zero(t, got.TrackedMessages)
	assert.True(t, got.Value.Null)
	assert.True(t, got.CreditClosesAt.Null)
}

// CartwheelBare has no Order, so no Reporting currency: no value, however many texts are tracked.
func TestWithoutAReportingCurrencyAnAutomationsRevenuePerRecipientHasNoValue(t *testing.T) {
	env := testhelper.Setup(t)

	got, _ := cartwheelAutomationFigures(t, env, fixtures.CartwheelBareID, fixtures.AutomationCartwheelBareCartID)

	assert.True(t, got.ReportingCurrency.Null)
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.True(t, got.Value.Null)
}

// Ada and Dot granted the tracking of Cartwheel's texts; the cart Automation texted the four texters,
// and Ada and Bea followed their links and ordered. Cartwheel then turns its default to dont_track,
// which withdraws Bea's and Cyd's texts and deletes nothing (ADR 0120): Bea's credit leaves the whole
// history's figure with her text, Ada's 30.00 over Ada's and Dot's two texts, while the
// Automation's revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedAutomationTextOutOfBothSides(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the default turned off is the withdrawal under test: the credited text leaves both sides of the figure
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)

	got, revenue := cartwheelAutomationFigures(t, env, fixtures.CartwheelID, fixtures.AutomationCartwheelCartTwoOrdersID)
	assert.EqualValues(t, 3000, got.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Value)
	assert.EqualValues(t, 2, revenue.Orders, "the revenue keeps Bea's Order")
	assert.EqualValues(t, 5000, revenue.Amount)
}

// Bea's later Order, inside the window of her kept click, is credited to nothing, since a click of
// a withdrawn text earns no credit: the figure reads as it did after the withdrawal.
func TestAWithdrawnAutomationTextsClickCreditsNoLaterOrder(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the default turned off is the withdrawal after which the later Order must be credited to nothing
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)
	withdrawn, _ := cartwheelAutomationFigures(t, env, fixtures.CartwheelID, fixtures.AutomationCartwheelCartTwoOrdersID)
	require.EqualValues(t, 2, withdrawn.TrackedMessages, "the default withdrew Bea's and Cyd's texts")

	// test writes: Bea's later Order is the event under test: the click of her withdrawn text must earn it no credit
	env.ShopOrder(t, fixtures.CartwheelID, fixtures.ContactCartwheelBeaPhone, "Order Completed", shopOrder("B-2", "15.00", "USD"))

	got, revenue := cartwheelAutomationFigures(t, env, fixtures.CartwheelID, fixtures.AutomationCartwheelCartTwoOrdersID)
	assert.Equal(t, withdrawn, got)
	assert.EqualValues(t, 2, revenue.Orders, "Bea's later Order is credited to nothing")
	assert.EqualValues(t, 5000, revenue.Amount)
}
