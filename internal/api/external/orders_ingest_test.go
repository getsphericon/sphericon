package external_test

import (
	"net/http"
	"strconv"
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
	raw := make(externalapi.JsonObject, len(props))
	for k, v := range props {
		raw[k] = jx.Raw(v)
	}
	return externalapi.EventInput{
		SubjectId:  "user:" + fixtures.ContactAliceEmail,
		Action:     action,
		Properties: externalapi.NewOptNilJsonObject(raw),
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
		c := env.ExternalVia(t, bearer, testhelper.EditBody(func(body map[string]any) {
			body["events"].([]any)[0].(map[string]any)["occurredAt"] = at.Format(time.RFC3339Nano)
		}))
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

// An accepted financial identity must be repeated with its lines (ADR 0249): a repeat that names
// other products is a conflict, one that says nothing of products agrees with any.
const linesA = `[{"sku":"A","quantity":1}]`

// repeatOfCompletion accepts a completion with the products first, then sends it again with repeat
// and answers what the repeat got. An empty products sends none.
func repeatOfCompletion(t *testing.T, c *externalapi.Client, name, first, repeat string) error {
	t.Helper()
	send := func(products string) error {
		props := map[string]string{"order_id": strconv.Quote("lines-" + name), "total": `10`, "currency": `"USD"`}
		if products != "" {
			props["products"] = products
		}
		// test writes: the repeat is accepted when its lines agree and refused when they differ
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{orderEvent("Order Completed", props)}})
	}
	require.NoError(t, send(first), name)
	return send(repeat)
}

func TestARepeatThatAgreesOnItsLinesIsAccepted(t *testing.T) {
	c := testhelper.Setup(t).ExternalScoped(t, apitokens.ScopeEventsWrite)
	for name, tc := range map[string]struct{ first, repeat string }{
		"identical":                 {linesA, linesA},
		"no products on the repeat": {linesA, ""},
		"a float for an integer":    {linesA, `[{"sku":"A","quantity":1.0}]`},
		"keys that are not kept":    {linesA, `[{"sku":"A","quantity":1,"note":"gift"}]`},
		"products after none":       {"", linesA},
		"not a list is no claim":    {linesA, `"A"`},
	} {
		err := repeatOfCompletion(t, c, name, tc.first, tc.repeat)
		require.NoError(t, err, name)
	}
}

func TestARepeatWithOtherLinesIsRefusedAsAConflict(t *testing.T) {
	c := testhelper.Setup(t).ExternalScoped(t, apitokens.ScopeEventsWrite)
	for name, tc := range map[string]struct{ first, repeat string }{
		"other products": {linesA, `[{"sku":"B","quantity":1}]`},
		"an empty list":  {linesA, `[]`},
	} {
		err := repeatOfCompletion(t, c, name, tc.first, tc.repeat)
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, name)
		assert.Contains(t, refused.Detail.Or(""), "conflict", name)
	}
}

func TestARepeatedUpdateRepeatsItsLinesAndACompletionIsComparedWithItsOwn(t *testing.T) {
	const a, b = `[{"sku":"A"}]`, `[{"sku":"B"}]`
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	send := func(action, products, id string) error {
		in := orderEvent(action, map[string]string{"order_id": `"lines-2"`, "total": `10`, "currency": `"USD"`, "products": products})
		if id != "" {
			in.ClientEventId = externalapi.NewOptNilClientEventId(externalapi.ClientEventId(id))
		}
		// test writes: a repeat is compared with the lines of its own accepted fact
		return testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	require.NoError(t, send("Order Completed", a, ""))
	require.NoError(t, send("Order Updated", b, "update-1"))

	require.NoError(t, send("Order Updated", b, "update-1"), "the update repeated")
	testhelper.ExternalRefusal(t, send("Order Updated", a, "update-1"), http.StatusBadRequest, "the update with other lines")
	require.NoError(t, send("Order Completed", a, ""), "the completion repeated after an update")
	testhelper.ExternalRefusal(t, send("Order Completed", b, ""), http.StatusBadRequest, "the completion with the update's lines")
}
