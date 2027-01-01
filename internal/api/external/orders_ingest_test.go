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

func TestAnAmountWithMorePlacesThanItsCurrencyOrAnUnknownCurrencyIsRefusedWithAReason(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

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
		// test writes: each bad amount or currency is refused with its reason and nothing is published
		err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{orderEvent("Order Completed", tc.props)}})
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, name)
		assert.Contains(t, refused.Detail.Or(""), tc.reason, name)
	}
	published := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, published, "nothing was published")
}

func TestAChangeWithoutACurrencyIsCheckedAgainstTheCurrencyOfItsOrder(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	// fixture-order-1 is Alice's Order OrderAcme, in USD.
	// test writes: refused by the USD of fixture-order-1
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderEvent("Order Refunded", map[string]string{"order_id": `"fixture-order-1"`, "total": `10.555`}),
	}})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "total has more than 2 decimal places, which USD allows")
}

func TestAChangeWithoutACurrencyBeforeItsOrderIsCheckedAsANumber(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	refund := func(total string) error {
		// test writes: a number is accepted, a string is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
			orderEvent("Order Refunded", map[string]string{"order_id": `"not-yet"`, "total": total}),
		}})
	}

	require.NoError(t, refund(`10.5`), "a number is a total")
	testhelper.ExternalRefusal(t, refund(`"10"`), http.StatusBadRequest, "a string is not")
	testhelper.ExternalRefusal(t, refund("1."+strings.Repeat("0", 64)), http.StatusBadRequest, "nor is a number of endless digits")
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

func TestConflictingCompletionIsRefusedBeforeProjection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	complete := func(total string) error {
		in := orderEvent("Order Completed", map[string]string{"order_id": `"checkout-1"`, "total": total, "currency": `"USD"`})
		// test writes: an equal total is accepted, a different one is refused as a conflict
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	require.NoError(t, complete("35"))
	require.NoError(t, complete("35.00"))
	refused := testhelper.ExternalRefusal(t, complete("36"), http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "conflict")
}

func TestRepeatedCompletionComparesTheExactInstantSentOnTheWire(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeEventsWrite)
	at := time.Now().UTC().Add(-time.Minute).Truncate(time.Microsecond).Add(100 * time.Nanosecond)
	submit := func(at time.Time) error {
		c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
			body["events"].([]any)[0].(map[string]any)["occurredAt"] = at.Format(time.RFC3339Nano)
		})))
		// test writes: the same instant in another zone is accepted, a nanosecond later is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
			orderEvent("Order Completed", map[string]string{"order_id": `"instant"`, "total": "12", "currency": `"USD"`}),
		}})
	}
	require.NoError(t, submit(at))
	require.NoError(t, submit(at.In(time.FixedZone("shop", -5*60*60))))
	testhelper.ExternalRefusal(t, submit(at.Add(time.Nanosecond)), http.StatusBadRequest)
}

func TestTheShopCanRetryAnExistingFixturePurchaseButCannotReplaceIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	complete := func(total string) error {
		// test writes: a retry with its total is accepted, another total is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
			orderEvent("Order Completed", map[string]string{"order_id": `"fixture-order-1"`, "total": total, "currency": `"USD"`}),
		}})
	}
	require.NoError(t, complete("49.99"))
	testhelper.ExternalRefusal(t, complete("50"), http.StatusBadRequest)
}

func TestAnAcceptedLivePurchaseCanBeRetriedAfterTheLiveWindow(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	at := externalapi.NewOptNilTimestamp(externalapi.Timestamp(clock.Now()))
	submit := func(orderID string) error {
		in := orderEvent("Order Completed", map[string]string{"order_id": orderID, "total": "12", "currency": `"USD"`})
		in.OccurredAt = at
		// test writes: a retry after the live window is accepted, a new purchase is refused as backfill
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	require.NoError(t, submit(`"first"`))
	clock.Advance(40 * 24 * time.Hour)
	require.NoError(t, submit(`"first"`))
	refused := testhelper.ExternalRefusal(t, submit(`"new-purchase"`), http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "backfill")
}

// The refusal of a repeated order fact names what disagrees, never the accepted value, and advises a new
// Order Updated only where one corrects the Order: its amount and its lines, not its currency or its time.
func TestARepeatedOrderFactThatDiffersIsRefusedByTheFieldThatDiffers(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	accepted := eventsNow.Add(-time.Hour)
	complete := func(at time.Time, total, currency, sku string) error {
		in := orderEvent("Order Completed", map[string]string{
			"order_id": `"named-1"`, "total": total, "currency": currency, "products": testhelper.Document(t, []any{map[string]any{"sku": json.RawMessage(sku)}}),
		})
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
		// test writes: an identical repeat is accepted and records nothing, a different one is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	require.NoError(t, complete(accepted, `35`, `"USD"`, `"A"`))
	require.NoError(t, complete(accepted, `35`, `"USD"`, `"A"`), "an identical repeat")
	update := func(total, sku string) error {
		in := orderEvent("Order Updated", map[string]string{"order_id": `"named-1"`, "total": total, "products": testhelper.Document(t, []any{map[string]any{"sku": json.RawMessage(sku)}})})
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(accepted))
		in.ClientEventID = externalapi.NewOptNilClientEventID("named-update")
		// test writes: the first Update is accepted, a different one under its ID is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	require.NoError(t, update(`40`, `"A"`), "a correction of the amount")
	later := accepted.Add(time.Minute)
	detailOf := func(name string, refused error) string {
		return testhelper.ExternalRefusal(t, refused, http.StatusBadRequest, name).Detail.Or("")
	}

	for name, tc := range map[string]struct {
		refused error
		differs string
	}{
		"lines":          {complete(accepted, `35`, `"USD"`, `"B"`), "its lines differ"},
		"lines and time": {complete(later, `35`, `"USD"`, `"B"`), "its lines differ"},
		"amount":         {complete(accepted, `36`, `"USD"`, `"A"`), "its action, order, amount or refund differs"},
		"update amount":  {update(`41`, `"A"`), "its action, order, amount or refund differs"},
		"update lines":   {update(`40`, `"B"`), "its lines differ"},
	} {
		detail := detailOf(name, tc.refused)
		assert.Contains(t, detail, tc.differs, name)
		assert.Contains(t, detail, "send a new Order Updated", name)
	}
	for name, tc := range map[string]struct {
		refused error
		differs string
	}{
		"time":                {complete(later, `35`, `"USD"`, `"A"`), "its time differs"},
		"currency":            {complete(accepted, `35`, `"EUR"`, `"A"`), "an Order keeps the currency it was completed in"},
		"currency and amount": {complete(accepted, `36`, `"EUR"`, `"A"`), "its currency differs"},
	} {
		detail := detailOf(name, tc.refused)
		assert.Contains(t, detail, tc.differs, name)
		assert.NotContains(t, detail, "Order Updated", name)
	}
	actions := lo.Map(queuedCollected(t, env), func(r collectedRow, _ int) string { return r.event.Action })
	assert.Equal(t, []string{"Order Completed", "Order Updated"}, actions, "only the accepted facts were recorded")
}

// A new Order Updated changes neither an accepted refund nor a cancellation, so their refusals do not
// advise one, whatever differs.
func TestARepeatedRefundOrCancellationThatDiffersIsRefusedAsFinal(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	accepted := eventsNow.Add(-time.Hour)
	send := func(action string, at time.Time, props map[string]string) error {
		in := orderEvent(action, props)
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID("final-" + action))
		// test writes: the first of each action is accepted, a different repeat is refused
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	refund := func(total, currency string) map[string]string {
		return map[string]string{"order_id": `"fixture-order-1"`, "refund_id": `"back-1"`, "total": total, "currency": currency}
	}
	cancel := func(orderID string) map[string]string { return map[string]string{"order_id": orderID} }
	require.NoError(t, send("Order Refunded", accepted, refund(`5`, `"USD"`)))
	require.NoError(t, send("Order Cancelled", accepted, cancel(`"fixture-order-1"`)))
	later := accepted.Add(time.Minute)

	for name, tc := range map[string]struct {
		refused error
		differs string
		final   string
	}{
		"refund amount":      {send("Order Refunded", accepted, refund(`6`, `"USD"`)), "amount or refund differs", "an accepted refund does not change"},
		"refund currency":    {send("Order Refunded", accepted, refund(`5`, `"EUR"`)), "its currency differs", "an accepted refund does not change"},
		"refund time":        {send("Order Refunded", later, refund(`5`, `"USD"`)), "its time differs", "an accepted refund does not change"},
		"cancellation time":  {send("Order Cancelled", later, cancel(`"fixture-order-1"`)), "its time differs", "an accepted cancellation does not change"},
		"cancellation order": {send("Order Cancelled", accepted, cancel(`"other"`)), "order, amount or refund differs", "an accepted cancellation does not change"},
	} {
		problem := testhelper.ExternalRefusal(t, tc.refused, http.StatusBadRequest, name)
		detail := problem.Detail.Or("")
		assert.Contains(t, detail, tc.differs, name)
		assert.Contains(t, detail, tc.final, name)
		assert.NotContains(t, detail, "Order Updated", name)
	}
}
