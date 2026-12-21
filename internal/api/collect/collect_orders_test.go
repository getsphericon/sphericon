package collect_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func orderCompleted(total string) collectapi.CollectEventInput {
	return collectapi.CollectEventInput{
		VisitorID: "v-1",
		Action:    "Order Completed",
		Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
			"order_id": jx.Raw(`"T-1"`), "total": jx.Raw(total), "currency": jx.Raw(`"USD"`),
		}),
	}
}

func TestTheTrackerRefusesAnOrderAmountWithTooManyPlaces(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{orderCompleted("9.999")},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "total has more than 2 decimal places")
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

func TestTheTrackerTakesAValidOrder(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{orderCompleted("9.99")},
	})

	require.NoError(t, err)
	order := env.QueuedOne(t, events.NameCollected, map[string]any{"action": "Order Completed"})
	assert.Equal(t, "v-1", order.Data["visitorId"])
}

func TestTheTrackerRefusesAnOrderCompletedWithoutACurrency(t *testing.T) {
	env := testhelper.Setup(t)
	in := orderCompleted("9.99")
	delete(in.Properties.Value, "currency")

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{in},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "currency is required")
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

func TestTheTrackerRefusesAnUnknownCurrencyCode(t *testing.T) {
	env := testhelper.Setup(t)
	in := orderCompleted("9.99")
	in.Properties.Value["currency"] = jx.Raw(`"QQQ"`)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{in},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), `currency "QQQ" is not a known ISO 4217 code`)
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

func TestTheTrackerRefusesARepeatedOrderWithOtherProductsAndSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	// fixture-order-lines is Acme's, accepted in USD for 10 with one product A.
	in := collectapi.CollectEventInput{
		VisitorID: "v-1",
		Action:    "Order Completed",
		Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
			"order_id": jx.Raw(`"fixture-order-lines"`), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`),
			"products": jx.Raw(`[{"sku":"B","quantity":1}]`),
		}),
	}

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{in}})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "its lines differ")
}
