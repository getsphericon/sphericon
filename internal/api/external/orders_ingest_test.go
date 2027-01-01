package external_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func orderEvent(action string, props map[string]string) externalapi.EventInput {
	raw := make(externalapi.JSONObject, len(props))
	for k, v := range props {
		raw[k] = jx.Raw(v)
	}
	return externalapi.EventInput{
		SubjectID:  externalapi.NewOptNilString("user:" + fixtures.ContactAliceEmail),
		Action:     action,
		Properties: externalapi.NewOptNilJSONObject(raw),
	}
}

func TestAnOrderCompletedIsAcceptedUnderItsOwnName(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	// test writes: the Event is queued as Collected
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderEvent("Order Completed", map[string]string{"order_id": `"A-1"`, "total": `19.99`, "currency": `"USD"`}),
	}})

	require.NoError(t, err)
	collected := env.QueuedOne(t, events.NameCollected, map[string]any{"action": "Order Completed"})
	assert.Equal(t, events.NameCollected, collected.Envelope.Name)
}

// orderKeeper is an /api client of PeopleDesk that records Events: its accepted order facts are
// fixtures.
func orderKeeper(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeEventsWrite))
}

// recordOrders sends the Events and returns the refusal of the first that was refused.
func recordOrders(t *testing.T, c *externalapi.Client, sent ...externalapi.EventInput) error {
	t.Helper()
	// test writes: the Events are the operation under test: every caller checks the answer
	return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: sent})
}

// ordersClient is an /api client that records Events.
func ordersClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalScoped(t, apitokens.ScopeEventsWrite)
}

func TestAnAmountWithMorePlacesThanItsCurrencyOrAnUnknownCurrencyIsRefusedWithAReason(t *testing.T) {
	for name, tc := range map[string]struct {
		props  map[string]string
		reason string
	}{
		"too many places":   {map[string]string{"order_id": `"A-1"`, "total": `19.999`, "currency": `"USD"`}, "total has more than 2 decimal places"},
		"places on a yen":   {map[string]string{"order_id": `"A-1"`, "total": `10.5`, "currency": `"JPY"`}, "total has more than 0 decimal places"},
		"unknown currency":  {map[string]string{"order_id": `"A-1"`, "total": `5`, "currency": `"QQQ"`}, `currency "QQQ" is not a known ISO 4217 code`},
		"no order id":       {map[string]string{"total": `5`, "currency": `"USD"`}, "order_id is required"},
		"no total":          {map[string]string{"order_id": `"A-1"`, "currency": `"USD"`}, "total is required"},
		"total is text":     {map[string]string{"order_id": `"A-1"`, "total": `"12"`, "currency": `"USD"`}, "total must be a number"},
		"total is negative": {map[string]string{"order_id": `"A-1"`, "total": `-5`, "currency": `"USD"`}, "total must not be negative"},
		"no currency":       {map[string]string{"order_id": `"A-1"`, "total": `5`}, "currency is required"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := ordersClient(t, env)

			err := recordOrders(t, c, orderEvent("Order Completed", tc.props))

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Detail.Or(""), tc.reason)
			published := env.QueuedEnvelopes(t, events.NameCollected)
			assert.Empty(t, published, "nothing was published")
		})
	}
}

// fixture-order-1 is Alice's Order OrderAcme, in USD.
func TestAChangeWithoutACurrencyIsCheckedAgainstTheCurrencyOfItsOrder(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := ordersClient(t, env)

	err := recordOrders(t, c, orderEvent("Order Refunded", map[string]string{"order_id": `"fixture-order-1"`, "total": `10.555`}))

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "total has more than 2 decimal places, which USD allows")
	published := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, published)
}

func TestAChangeWithoutACurrencyBeforeItsOrderIsCheckedAsANumber(t *testing.T) {
	for name, tc := range map[string]struct {
		total    string
		answered func(*testing.T, error)
		actions  []string
	}{
		"a number is a total":               {`10.5`, acceptedEvent, []string{"Order Refunded"}},
		"a string is not":                   {`"10"`, refusedEvent, []string{}},
		"nor is a number of endless digits": {"1." + strings.Repeat("0", 64), refusedEvent, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := ordersClient(t, env)

			err := recordOrders(t, c, orderEvent("Order Refunded", map[string]string{"order_id": `"not-yet"`, "total": tc.total}))

			tc.answered(t, err)
			actions := recordedActions(t, env)
			assert.Equal(t, tc.actions, actions)
		})
	}
}

func acceptedEvent(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err)
}

func refusedEvent(t *testing.T, err error) {
	t.Helper()
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestTheBatchReportsAnOrderRefusalPerItemAndTakesTheOthers(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	batch, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderEvent("Order Completed", map[string]string{"order_id": `"A-1"`, "total": `1.234`, "currency": `"USD"`}),
		orderEvent("Product Viewed", map[string]string{"total": `1.234`, "currency": `"QQQ"`}),
		orderEvent("Order Completed", map[string]string{"order_id": `"A-2"`, "total": `1.23`, "currency": `"USD"`}),
	}}, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	statuses := lo.Map(batch.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	assert.Equal(t, []externalapi.EventResultStatus{
		externalapi.EventResultStatusFailed, externalapi.EventResultStatusAccepted, externalapi.EventResultStatusAccepted,
	}, statuses)
	assert.Contains(t, batch.Results[0].Error.Value.Detail.Or(""), "total has more than 2 decimal places")
}

func TestAnOrderIsRefusedOnlyForWhatSphericonReads(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	// test writes: accepted although the fields Sphericon does not read are bad
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderEvent("Order Completed", map[string]string{
			"order_id": `"A-1"`, "total": `5`, "currency": `"USD"`,
			"revenue": `-1`, "discount": `0.001`, "tax": `0.001`, "shipping": `"free"`,
		}),
	}})

	require.NoError(t, err)
}

// refusedAsAnother is the refusal of a repeat that disagrees with the accepted fact in what differs.
func refusedAsAnother(differs string) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, refused.Detail.Or(""), differs)
	}
}

// checkout-1 was accepted for 35 and no Order is projected from it yet.
func TestConflictingCompletionIsRefusedBeforeProjection(t *testing.T) {
	for name, tc := range map[string]struct {
		total    string
		answered func(*testing.T, error)
	}{
		"an equal total is accepted":  {"35.00", acceptedEvent},
		"another total is a conflict": {"36", refusedAsAnother("conflict")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := orderKeeper(t, env)

			err := recordOrders(t, c, orderEvent("Order Completed", map[string]string{"order_id": `"checkout-1"`, "total": tc.total, "currency": `"USD"`}))

			tc.answered(t, err)
			actions := recordedActions(t, env)
			assert.Empty(t, actions, "nothing more is recorded")
		})
	}
}

// The completion of instant was accepted at an instant of one hundred nanoseconds past a second.
func TestRepeatedCompletionComparesTheExactInstantSentOnTheWire(t *testing.T) {
	at := eventsNow.Add(-time.Minute).Add(100 * time.Nanosecond)
	for name, tc := range map[string]struct {
		again    time.Time
		answered func(*testing.T, error)
	}{
		"the same instant in another zone": {at.In(time.FixedZone("shop", -5*60*60)), acceptedEvent},
		"a nanosecond later":               {at.Add(time.Nanosecond), refusedAsAnother("its time differs")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			bearer := env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeEventsWrite)
			c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["events"].([]any)[0].(map[string]any)["occurredAt"] = tc.again.Format(time.RFC3339Nano)
			})))

			err := recordOrders(t, c, orderEvent("Order Completed", map[string]string{"order_id": `"instant"`, "total": "12", "currency": `"USD"`}))

			tc.answered(t, err)
			actions := recordedActions(t, env)
			assert.Empty(t, actions, "nothing more is recorded")
		})
	}
}

// fixture-order-1 was completed for 49.99: the shop's retry of it is accepted, another total is not.
func TestTheShopCanRetryAnExistingFixturePurchaseButCannotReplaceIt(t *testing.T) {
	for name, tc := range map[string]struct {
		total    string
		answered func(*testing.T, error)
	}{
		"a retry":       {"49.99", acceptedEvent},
		"another total": {"50", refusedAsAnother("amount or refund differs")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := ordersClient(t, env)

			err := recordOrders(t, c, orderEvent("Order Completed", map[string]string{"order_id": `"fixture-order-1"`, "total": tc.total, "currency": `"USD"`}))

			tc.answered(t, err)
			actions := recordedActions(t, env)
			assert.Empty(t, actions, "nothing more is recorded")
		})
	}
}

// livePurchase is a completion of orderID that happened at at.
func livePurchase(orderID string, at time.Time) externalapi.EventInput {
	in := orderEvent("Order Completed", map[string]string{"order_id": orderID, "total": "12", "currency": `"USD"`})
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	return in
}

// The purchase was accepted forty days ago, past the live window by now.
func TestAnAcceptedLivePurchaseCanBeRetriedAfterTheLiveWindow(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := orderKeeper(t, env)

	err := recordOrders(t, c, livePurchase(`"first"`, eventsNow.Add(-40*24*time.Hour)))

	require.NoError(t, err)
	actions := recordedActions(t, env)
	assert.Empty(t, actions, "nothing more is recorded")
}

func TestANewPurchasePastTheLiveWindowIsRefusedAsBackfill(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := ordersClient(t, env)

	err := recordOrders(t, c, livePurchase(`"new-purchase"`, eventsNow.Add(-40*24*time.Hour)))

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "backfill")
}

// namedFact is a fact of the Order named-1.
func namedFact(t *testing.T, action string, at time.Time, total, currency, sku string) externalapi.EventInput {
	t.Helper()
	props := map[string]string{
		"order_id": `"named-1"`, "total": total, "products": testhelper.Document(t, []any{map[string]any{"sku": json.RawMessage(sku)}}),
	}
	lo.Ternary(currency == "", func() {}, func() { props["currency"] = currency })()
	in := orderEvent(action, props)
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	return in
}

// namedUpdate is the Order Updated of named-1 under one client id.
func namedUpdate(t *testing.T, at time.Time, total, sku string) externalapi.EventInput {
	t.Helper()
	in := namedFact(t, "Order Updated", at, total, "", sku)
	in.ClientEventID = externalapi.NewOptNilClientEventID("named-update")
	return in
}

// recordedActions are the actions of the Events queued, in order.
func recordedActions(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(queuedCollected(t, env), func(r collectedRow, _ int) string { return r.event.Action })
}

// The refusal of a repeated order fact names what disagrees, never the accepted value, and advises a new
// Order Updated only where one corrects the Order: its amount and its lines, not its currency or its time.
// named-1 was completed for 35 with one line of sku A.
func TestARepeatedOrderFactThatDiffersIsRefusedByTheFieldThatDiffers(t *testing.T) {
	accepted := eventsNow.Add(-time.Hour)
	later := accepted.Add(time.Minute)
	for name, tc := range map[string]struct {
		at                   time.Time
		total, currency, sku string
		differs              string
		updatable            bool
	}{
		"lines":               {accepted, `35`, `"USD"`, `"B"`, "its lines differ", true},
		"lines and time":      {later, `35`, `"USD"`, `"B"`, "its lines differ", true},
		"amount":              {accepted, `36`, `"USD"`, `"A"`, "its action, order, amount or refund differs", true},
		"time":                {later, `35`, `"USD"`, `"A"`, "its time differs", false},
		"currency":            {accepted, `35`, `"EUR"`, `"A"`, "an Order keeps the currency it was completed in", false},
		"currency and amount": {accepted, `36`, `"EUR"`, `"A"`, "its currency differs", false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := orderKeeper(t, env)

			err := recordOrders(t, c, namedFact(t, "Order Completed", tc.at, tc.total, tc.currency, tc.sku))

			detail := testhelper.ExternalRefusal(t, err, http.StatusBadRequest).Detail.Or("")
			assert.Contains(t, detail, tc.differs)
			assert.Equal(t, tc.updatable, strings.Contains(detail, "Order Updated"), detail)
			assert.Equal(t, tc.updatable, strings.Contains(detail, "send a new Order Updated"), detail)
			actions := recordedActions(t, env)
			assert.Empty(t, actions, "nothing more is recorded")
		})
	}
}

// named-1 was completed for 35 and updated to 40 under the client id named-update.
func TestADifferentOrderUpdateUnderOneIDIsRefused(t *testing.T) {
	accepted := eventsNow.Add(-time.Hour)
	for name, tc := range map[string]struct{ total, sku, differs string }{
		"amount": {`41`, `"A"`, "its action, order, amount or refund differs"},
		"lines":  {`40`, `"B"`, "its lines differ"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := orderKeeper(t, env)

			err := recordOrders(t, c, namedUpdate(t, accepted, tc.total, tc.sku))

			detail := testhelper.ExternalRefusal(t, err, http.StatusBadRequest).Detail.Or("")
			assert.Contains(t, detail, tc.differs)
			assert.Contains(t, detail, "send a new Order Updated")
			actions := recordedActions(t, env)
			assert.Empty(t, actions, "nothing more is recorded")
		})
	}
}

// named-1 was completed for 35: the same fact again records nothing, a correction is recorded.
func TestAnAcceptedOrderTakesAnIdenticalRepeatAndACorrectionOfItsAmount(t *testing.T) {
	accepted := eventsNow.Add(-time.Hour)
	for name, tc := range map[string]struct {
		again   func(t *testing.T) externalapi.EventInput
		actions []string
	}{
		"an identical repeat records nothing": {
			func(t *testing.T) externalapi.EventInput {
				t.Helper()
				return namedFact(t, "Order Completed", accepted, `35`, `"USD"`, `"A"`)
			},
			[]string{},
		},
		"a correction of the amount": {
			func(t *testing.T) externalapi.EventInput {
				t.Helper()
				in := namedUpdate(t, accepted, `40`, `"A"`)
				in.ClientEventID = externalapi.NewOptNilClientEventID("named-correction")
				return in
			},
			[]string{"Order Updated"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := orderKeeper(t, env)

			err := recordOrders(t, c, tc.again(t))

			require.NoError(t, err)
			actions := recordedActions(t, env)
			assert.Equal(t, tc.actions, actions)
		})
	}
}

// A new Order Updated changes neither an accepted refund nor a cancellation, so their refusals do not
// advise one, whatever differs.
// The refund back-1 and the cancellation of final-1 are accepted.
func TestARepeatedRefundOrCancellationThatDiffersIsRefusedAsFinal(t *testing.T) {
	accepted := eventsNow.Add(-time.Hour)
	later := accepted.Add(time.Minute)
	fact := func(action string, at time.Time, props map[string]string) externalapi.EventInput {
		in := orderEvent(action, props)
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID("final-" + action))
		return in
	}
	refund := func(total, currency string) map[string]string {
		return map[string]string{"order_id": `"final-1"`, "refund_id": `"back-1"`, "total": total, "currency": currency}
	}
	cancel := func(orderID string) map[string]string { return map[string]string{"order_id": orderID} }
	const finalRefund, finalCancellation = "an accepted refund does not change", "an accepted cancellation does not change"

	for name, tc := range map[string]struct {
		again          externalapi.EventInput
		differs, final string
	}{
		"refund amount":      {fact("Order Refunded", accepted, refund(`6`, `"USD"`)), "amount or refund differs", finalRefund},
		"refund currency":    {fact("Order Refunded", accepted, refund(`5`, `"EUR"`)), "its currency differs", finalRefund},
		"refund time":        {fact("Order Refunded", later, refund(`5`, `"USD"`)), "its time differs", finalRefund},
		"cancellation time":  {fact("Order Cancelled", later, cancel(`"final-1"`)), "its time differs", finalCancellation},
		"cancellation order": {fact("Order Cancelled", accepted, cancel(`"other"`)), "order, amount or refund differs", finalCancellation},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := orderKeeper(t, env)

			err := recordOrders(t, c, tc.again)

			detail := testhelper.ExternalRefusal(t, err, http.StatusBadRequest).Detail.Or("")
			assert.Contains(t, detail, tc.differs)
			assert.Contains(t, detail, tc.final)
			assert.NotContains(t, detail, "Order Updated")
		})
	}
}
