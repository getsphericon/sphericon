package orderrecording_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Attribution (ADR 0064): an Order is credited, once, to the Broadcast or Automation whose email
// its Contact last clicked inside the Attribution window. The choice of that click is the Outbound
// message module's rule, tested there (outboundmessages.LastClick); these tests hold what the
// recording does with it: the window it asks over, the Order it stores the credit on, and what the
// reports make of the credit. The clicks are fixture Events of Emporium (fixtures/events.yml), one
// Contact per click history; the Orders Completed are handed to the module as the orders consumer
// hands them over.

const day = 24 * time.Hour

func ago(d time.Duration) time.Time { return time.Now().Add(-d) }

// completed is an Order Completed of 20.00 USD by the Contact at the given time.
func completed(id string, contactID int64, at time.Time) orders.OrderEvent {
	return orders.OrderEvent{
		Action:     orders.ActionCompleted,
		Properties: map[string]any{"order_id": id, "total": 20.0, "currency": "USD"},
		ContactID:  contactID, OccurredAt: at, EventID: "completed-" + id,
	}
}

// record hands the order Event to the module in Emporium, as the orders subscriber does, and
// returns the Order it is about.
func record(t *testing.T, env *testhelper.TestEnv, ev orders.OrderEvent) *ent.Order {
	t.Helper()
	return recordIn(t, env, fixtures.EmporiumID, ev)
}

// recordIn is record in the Workspace.
func recordIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, ev orders.OrderEvent) *ent.Order {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	// test writes: Prepare is the operation under test: every caller asserts the attribution of the Order it records
	require.NoError(t, testhelper.Module[*orderrecording.UseCase](env).Prepare(t.Context(), s, ev))
	// test writes: Record is the operation under test: every caller asserts the attribution of the Order it records
	require.NoError(t, testhelper.Module[*orderrecording.UseCase](env).Record(t.Context(), s, ev))
	return orderIn(t, env, workspaceID, ev.Properties["order_id"].(string))
}

func orderOf(t *testing.T, env *testhelper.TestEnv, id string) *ent.Order {
	t.Helper()
	return orderIn(t, env, fixtures.EmporiumID, id)
}

func orderIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, id string) *ent.Order {
	t.Helper()
	return scoped.New(env.DB, workspaceID).Order().Query().Where(order.OrderID(id)).OnlyX(t.Context())
}

// placeOrder is the Contact's Order Completed now.
func placeOrder(t *testing.T, env *testhelper.TestEnv, contactID int64, id string) *ent.Order {
	t.Helper()
	return record(t, env, completed(id, contactID, time.Now()))
}

func creditedTo(o *ent.Order) (broadcast, automation int64) {
	if o.BroadcastID != nil {
		broadcast = *o.BroadcastID
	}
	if o.AutomationID != nil {
		automation = *o.AutomationID
	}
	return broadcast, automation
}

// creditedMessage is the Outbound message whose click earned the Order its credit, 0 for none.
func creditedMessage(o *ent.Order) int64 {
	if o.CreditedMessageID == nil {
		return 0
	}
	return *o.CreditedMessageID
}

func TestAnOrderIsCreditedToTheBroadcastTheContactClicked(t *testing.T) {
	env := testhelper.Setup(t)
	click := env.Unscoped.Event.GetX(t.Context(), fixtures.EventClickerBroadcastClickID)

	o := placeOrder(t, env, fixtures.ContactClickerBroadcastID, "C-1")

	b, a := creditedTo(o)
	assert.EqualValues(t, fixtures.BroadcastEmporiumID, b)
	assert.Zero(t, a)
	assert.EqualValues(t, fixtures.OutboundEmporiumBroadcastClickID, creditedMessage(o), "the email that was clicked")
	require.NotNil(t, o.CreditedClickAt)
	assert.WithinDuration(t, click.OccurredAt, *o.CreditedClickAt, 0, "the time of the click")
}

// emporiumClicksStep is the Step of the Emporium clicks version that sent the clicked Automation
// email (fixtures/outbound_messages.yml, OutboundEmporiumAutomationClick).
var emporiumClicksStep = externalapi.StepID(uuid.MustParse("0245f8a8-d748-5892-a036-75c8761fefa4"))

// clicksStepRevenue is what the Emporium clicks Automation's report on /api shows its Step earned
// (ADR 0191): the amount of its version 1's Step figure, and of the Step by its id over every
// version.
func clicksStepRevenue(t *testing.T, env *testhelper.TestEnv) (version, step externalapi.MoneyAmount) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EmporiumID, apitokens.ScopeAutomationsRead))
	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationEmporiumClicksID)})
	require.NoError(t, err)
	inVersion, found := lo.Find(report.VersionSteps, func(f externalapi.AutomationVersionStepFigures) bool {
		return f.Version == 1 && f.StepID == emporiumClicksStep
	})
	require.True(t, found, "the report shows version 1's Step")
	byID, found := lo.Find(report.Steps, func(f externalapi.AutomationStepFigures) bool { return f.StepID == emporiumClicksStep })
	require.True(t, found, "the report shows the Step")
	return inVersion.RevenuePerRecipient.Amount, byID.RevenuePerRecipient.Amount
}

// The credit names the clicked message's version and Step, so the Order shows on that Step's figure.
func TestAnOrderCreditedByAnAutomationClickCountsOnTheMessagesStep(t *testing.T) {
	env := testhelper.Setup(t)

	placeOrder(t, env, fixtures.ContactClickerAutomationID, "C-1")

	version, step := clicksStepRevenue(t, env)
	assert.EqualValues(t, "20.00", version)
	assert.EqualValues(t, "20.00", step)
}

func TestAnOrderCreditedByABroadcastClickCountsOnNoAutomationStep(t *testing.T) {
	env := testhelper.Setup(t)

	placeOrder(t, env, fixtures.ContactClickerBroadcastID, "C-1")

	version, step := clicksStepRevenue(t, env)
	assert.EqualValues(t, "0.00", version)
	assert.EqualValues(t, "0.00", step)
}

// A refusal of tracking by the clicked message's Destination takes the whole credit, its version
// and Step with it (ADR 0120): the Step's figure loses the Order.
func TestARefusalTakesTheCreditOffItsStep(t *testing.T) {
	env := testhelper.Setup(t)
	placeOrder(t, env, fixtures.ContactClickerAutomationID, "C-1")
	_, credited := clicksStepRevenue(t, env)

	// test writes: the withdrawal is the operation under test: a refusal must take the credit off its step
	err := testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(t.Context(), scoped.New(env.DB, fixtures.EmporiumID),
		trackingwithdrawal.Refusal{Channel: channels.Email, Destination: fixtures.OutboundEmporiumAutomationClickDestination})
	require.NoError(t, err)

	cleared := orderOf(t, env, "C-1")
	_, a := creditedTo(cleared)
	version, step := clicksStepRevenue(t, env)
	assert.EqualValues(t, "20.00", credited, "the Step counted the Order before the refusal")
	assert.Zero(t, a)
	assert.EqualValues(t, "0.00", version)
	assert.EqualValues(t, "0.00", step)
}

// The withdrawal of a message's tracking stays on the message, which is kept at any age (ADR 0120,
// ADR 0215): a thousand days on, a Backfilled Order dated by the clicks passes over the withdrawn
// Broadcast email's later click for the Automation's earlier one.
func TestAClickOfAWithdrawnMessageCreditsNoOrderAtAnyAge(t *testing.T) {
	later := time.Now().Add(1000 * day)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return later }))

	o := recordIn(t, env, fixtures.EmporiumWithdrawnID, completed("W-1", fixtures.ContactClickerWithdrawnID, env.FixturesNow()))

	b, a := creditedTo(o)
	assert.Zero(t, b, "the withdrawn Broadcast email's click credits nothing")
	assert.EqualValues(t, fixtures.AutomationEmporiumWithdrawnID, a, "the Automation's earlier click does")
	assert.EqualValues(t, fixtures.OutboundEmporiumWithdrawnAutomationID, creditedMessage(o))
}

// Clicks: the Broadcast 6 days ago and a day ahead.
func TestAClickBeforeTheWindowOrAfterTheOrderCreditsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	o := placeOrder(t, env, fixtures.ContactClickerOutsideWindowID, "C-1")

	b, a := creditedTo(o)
	assert.Zero(t, b, "a click six days old is outside the 5 days; one after the order is no cause of it")
	assert.Zero(t, a)
	assert.Zero(t, creditedMessage(o), "nor any message")
	assert.Nil(t, o.CreditedClickAt)
}

// A Backfilled Order of two days ago is looked for a click up to its own time: the Contact's
// Broadcast click a day ago came after it and is no cause of it.
func TestAClickAfterABackfilledOrderCreditsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	o := record(t, env, completed("B-1", fixtures.ContactClickerBroadcastID, ago(2*day)))

	b, a := creditedTo(o)
	assert.Zero(t, b)
	assert.Zero(t, a)
	assert.Zero(t, creditedMessage(o))
	assert.Nil(t, o.CreditedClickAt)
}

// Clicks: the Broadcast 4 days ago.
func TestTheWindowIsTheWorkspacesAndAChangeLaterMovesNoOrder(t *testing.T) {
	env := testhelper.Setup(t)
	first := placeOrder(t, env, fixtures.ContactClickerWindowChangeID, "C-1")

	// The window change is the transition under test: an Order recorded before it keeps the credit it got.
	// test writes: the settings change is the operation under test: it must move no recorded order
	_, err := testhelper.Module[*workspaces.Module](env).SetRevenueSettings(t.Context(), scoped.New(env.DB, fixtures.EmporiumID), workspaces.SetRevenueSettingsInput{AttributionWindowDays: new(1)})
	require.NoError(t, err)
	second := placeOrder(t, env, fixtures.ContactClickerWindowChangeID, "C-2")

	b1, _ := creditedTo(orderOf(t, env, first.OrderID))
	b2, _ := creditedTo(second)
	assert.EqualValues(t, fixtures.BroadcastEmporiumID, b1, "credited under the 5 days it arrived in")
	assert.Zero(t, b2, "the 4 day old click is outside the 1 day that holds now")
}

// The click is stored by the tracker's publish, after the Order arrived: the Order is dated an
// hour ahead, so the click, stored now, is dated before it.
func TestAClickStoredAfterTheOrderCreditsNothingThoughDatedBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	ev := completed("C-1", fixtures.ContactClickerNoneID, time.Now().Add(time.Hour))
	record(t, env, ev)

	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PublishIn(t.Context(), tx, &sendingevents.MessageClick{
			Channel: channels.Email, WorkspaceID: fixtures.EmporiumID, BroadcastID: fixtures.BroadcastEmporiumID,
			ContactID: fixtures.ContactClickerNoneID, Email: fixtures.ContactClickerNoneEmail, URL: "https://shop.test/",
			OutboundMessageID: fixtures.OutboundEmporiumClickerNoneID,
		})
	}))
	kept := record(t, env, ev) // the order again: the credit is not looked for a second time
	fresh := record(t, env, completed("C-2", fixtures.ContactClickerNoneID, ev.OccurredAt))

	b, a := creditedTo(kept)
	assert.Zero(t, b)
	assert.Zero(t, a)
	b, _ = creditedTo(fresh)
	assert.EqualValues(t, fixtures.BroadcastEmporiumID, b, "a new Order at the same time is credited by the click")
	assert.EqualValues(t, fixtures.OutboundEmporiumClickerNoneID, creditedMessage(fresh))
}

func TestAnOrderOfNoKnownContactIsUnattributed(t *testing.T) {
	env := testhelper.Setup(t)

	guest := record(t, env, completed("G-1", 0, time.Now()))

	b, a := creditedTo(guest)
	assert.Zero(t, b)
	assert.Zero(t, a)
	assert.Nil(t, guest.ContactID)
}

// An order Event that arrives before its Order Completed is held and applied once the Order
// exists: its Movement goes to the Broadcast the Order is credited to.
func TestAnEarlyRefundMovesTheRevenueOfTheMessageTheOrderIsCreditedTo(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.EmporiumID)
	refund := orders.OrderEvent{
		Action:     orders.ActionRefunded,
		Properties: map[string]any{"order_id": "C-1", "total": 5.0, "currency": "USD"},
		ContactID:  fixtures.ContactClickerBroadcastID, OccurredAt: ago(time.Hour), EventID: "refunded-C-1",
	}
	require.NoError(t, testhelper.Module[*orderrecording.UseCase](env).Record(t.Context(), s, refund))

	placeOrder(t, env, fixtures.ContactClickerBroadcastID, "C-1")

	got, err := testhelper.Module[*orders.Revenues](env).CreditedToBroadcasts(t.Context(), s, fixtures.BroadcastEmporiumID)
	require.NoError(t, err)
	assert.Equal(t, orders.Credited{Orders: 1, Amount: testhelper.USD("15.00")}, got.ByID[fixtures.BroadcastEmporiumID])
}

// A completion sent with no Contact is recorded for the Contact an Identify stitched it onto, but
// takes none of that Contact's clicks: only a purchase of a Contact known when they bought is
// credited (orders.CanAttribute).
func TestAGuestOrderStitchedOntoAContactWhoClickedIsUnattributed(t *testing.T) {
	env := testhelper.Setup(t)
	ev := completed("G-2", fixtures.ContactClickerBroadcastID, time.Now())
	ev.Anonymous = true

	guest := record(t, env, ev)

	b, a := creditedTo(guest)
	assert.Zero(t, b)
	assert.Zero(t, a)
	assert.EqualValues(t, fixtures.ContactClickerBroadcastID, lo.FromPtr(guest.ContactID))
}
