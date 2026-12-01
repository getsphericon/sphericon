package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

// Revenue per recipient of an Automation's whole history (ADR 0191): its attributed revenue over its
// tracked messages, live and pruned. The shop reports a cart left by Lacuna's texters, Ada, Bea, Cyd
// and Dot, and Lacuna's cart Automation texts each of them a Short tracked link to it; a texter
// follows hers and the shop reports her Order through /api. The Automation's report and list read
// the figure.

// textCarts has the shop report a cart left by each of the texters at phones, so the Automation
// that starts on action texts each of them, and returns the times just before and just after.
func textCarts(t *testing.T, env *testhelper.TestEnv, action string, phones ...string) (before, after time.Time) {
	t.Helper()
	before = time.Now()
	for _, phone := range phones {
		env.ShopEvent(t, fixtures.LacunaID, phone, action)
	}
	return before, time.Now()
}

// lacunaAutomationPerRecipient reads a Lacuna Automation's Revenue per recipient on its report, and
// asserts that its amount is the report's revenue, as it is while no default withdrew a credited
// text, and that the list shows the same figure.
func lacunaAutomationPerRecipient(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.RevenuePerRecipient {
	t.Helper()
	figure, revenue := lacunaAutomationFigures(t, env, id)
	assert.Equal(t, revenue.Amount, figure.Amount, "the amount is the Automation's revenue")
	return figure
}

// lacunaAutomationFigures reads a Lacuna Automation's Revenue per recipient and revenue on its
// report, and asserts that the list and the single read show the same figure.
func lacunaAutomationFigures(t *testing.T, env *testhelper.TestEnv, id int64) (siteapi.RevenuePerRecipient, siteapi.MessageRevenue) {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	report, err := lena.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceId: fixtures.LacunaPublicID, AutomationId: idStr(id)})
	require.NoError(t, err)
	list, err := lena.SiteAutomationsList(t.Context(), siteapi.SiteAutomationsListParams{WorkspaceId: fixtures.LacunaPublicID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	one, err := lena.SiteAutomationsGet(t.Context(), siteapi.SiteAutomationsGetParams{WorkspaceId: fixtures.LacunaPublicID, ID: idStr(id)})
	require.NoError(t, err)
	listed := automationListed(t, list.Items, id)
	figure := siteapi.NewOptRevenuePerRecipient(report.RevenuePerRecipient)
	assert.Equal(t, figure, listed.RevenuePerRecipient, "the list shows the report's figure")
	assert.Equal(t, figure, one.RevenuePerRecipient, "the single read shows the report's figure")
	return report.RevenuePerRecipient, report.Revenue
}

// pruneLacuna runs message retention over Lacuna as it runs at the moment at, keeping the messages
// created in the window before it, and returns how many Automation messages it deleted.
func pruneLacuna(t *testing.T, env *testhelper.TestEnv, at time.Time, window time.Duration) int {
	t.Helper()
	retention := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), window,
		messageretention.Batch, func() time.Time { return at })
	pruned, err := retention.Prune(t.Context(), fixtures.LacunaID, messageretention.Budget)
	require.NoError(t, err)
	return pruned.Automation
}

func automationListed(t *testing.T, items []siteapi.SiteAutomationResource, id int64) siteapi.SiteAutomationResource {
	t.Helper()
	for i := range items {
		if int64(items[i].ID) == id {
			return items[i]
		}
	}
	require.FailNow(t, "automation not listed")
	return siteapi.SiteAutomationResource{}
}

// Bea's Order of 20.00 over the four tracked texts of the cart Automation is 500 cents per
// recipient, and the credit closes 5 days after the last text went out.
func TestAnAutomationsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	before, after := textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))

	got := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Amount)
	assert.EqualValues(t, 4, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Value)
	require.False(t, got.CreditClosesAt.Null)
	// The contract's timestamp is to the second.
	assert.WithinRange(t, time.Time(got.CreditClosesAt.Value), before.Truncate(time.Second).Add(attributionWindow), after.Add(attributionWindow))
}

// Cyd refused tracking before the cart was left, so her text went out untracked; Bea refuses after
// her Order, which withdraws her text's tracking and takes the credit of its click. Neither text
// counts on either side: nothing over Ada's and Dot's two.
func TestAnUntrackedOrWithdrawnAutomationTextCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	refuseLacunaTracking(t, env, fixtures.ContactLacunaCydPhone)
	textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	credited := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)

	refuseLacunaTracking(t, env, fixtures.ContactLacunaBeaPhone)

	got := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)
	assert.EqualValues(t, 2000, credited.Amount, "Bea's Order was credited through her click")
	assert.EqualValues(t, 3, credited.TrackedMessages, "Cyd's untracked text is not in it")
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(0), got.Value)
}

// The untracked cart Automation's SMS Step sends with link tracking off: its texts went out, but none
// is tracked, so it has no value and no credit to close, though the Workspace has a Reporting
// currency.
func TestAnAutomationsTextsSentWithLinkTrackingOffHaveNoRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("U-1", "20.00", "USD"))
	textCarts(t, env, "cart_abandoned_untracked", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone)

	got := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartUntrackedID)

	texts := env.Twilio.Messages()
	assert.Len(t, texts, 2, "the texts went out")
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency, "the first Order set it")
	assert.Zero(t, got.TrackedMessages)
	assert.True(t, got.Value.Null)
	assert.True(t, got.CreditClosesAt.Null)
}

// Lacuna has no Order yet, so no Reporting currency: no value, however many texts are tracked.
func TestWithoutAReportingCurrencyAnAutomationsRevenuePerRecipientHasNoValue(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone)

	got := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)

	assert.True(t, got.ReportingCurrency.Null)
	assert.Zero(t, got.Amount)
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.True(t, got.Value.Null)
}

// Message retention folds an Automation's old texts into its figures as it deletes them (ADR 0143):
// first Ada's tracked text and Cyd's untracked one, then Bea's and Dot's. The figure reads the same
// after each prune, its tracked messages and the close of its credit kept.
func TestAnAutomationsRevenuePerRecipientReadsTheSameAfterRetentionPrunesItsTexts(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	refuseLacunaTracking(t, env, fixtures.ContactLacunaCydPhone)
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaCydPhone)
	between := time.Now()
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	fresh := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)
	later := time.Now().Add(500 * 24 * time.Hour)

	first := pruneLacuna(t, env, later, later.Sub(between))
	partly := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)
	rest := pruneLacuna(t, env, later, 400*24*time.Hour)
	wholly := lacunaAutomationPerRecipient(t, env, fixtures.AutomationLacunaSmsCartID)

	assert.EqualValues(t, 3, fresh.TrackedMessages, "Cyd's untracked text is not in it")
	assert.Equal(t, siteapi.NewNilFloat64(2000.0/3), fresh.Value)
	assert.Equal(t, 2, first, "Ada's and Cyd's texts went first")
	assert.Equal(t, fresh, partly)
	assert.Equal(t, 2, rest, "then Bea's and Dot's")
	assert.Equal(t, fresh, wholly)
}

// Ada and Dot granted the tracking of Lacuna's texts; the cart Automation texts the four texters,
// and Ada and Bea follow their links and order. Lacuna then turns its default to dont_track, which
// withdraws Bea's and Cyd's texts and deletes nothing (ADR 0120): Bea's credit leaves the whole
// history's figure with her text, Ada's 30.00 over Ada's and Dot's two texts, while the
// Automation's revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedAutomationTextOutOfBothSides(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))

	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaPublicID)

	got, revenue := lacunaAutomationFigures(t, env, fixtures.AutomationLacunaSmsCartID)
	assert.EqualValues(t, 3000, got.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Value)
	assert.EqualValues(t, 2, revenue.Orders, "the revenue keeps Bea's Order")
	assert.EqualValues(t, 5000, revenue.Amount)
}

// Message retention then folds the Automation's texts into its figures and deletes them (ADR 0143):
// the figure reads as it did after the withdrawal, and Bea's later Order, inside the window of her
// kept click, is credited to nothing, since a click of a withdrawn text earns no credit.
func TestAWithdrawnAutomationTextsKeptClickCreditsNoOrderOnceTheTextIsPruned(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaPublicID)
	withdrawn, _ := lacunaAutomationFigures(t, env, fixtures.AutomationLacunaSmsCartID)
	pruned := pruneLacuna(t, env, time.Now().Add(500*24*time.Hour), 400*24*time.Hour)

	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-2", "15.00", "USD"))

	got, revenue := lacunaAutomationFigures(t, env, fixtures.AutomationLacunaSmsCartID)
	assert.Equal(t, 4, pruned, "the texts are gone")
	assert.Equal(t, withdrawn, got)
	assert.EqualValues(t, 2, revenue.Orders, "Bea's later Order is credited to nothing")
	assert.EqualValues(t, 5000, revenue.Amount)
}
