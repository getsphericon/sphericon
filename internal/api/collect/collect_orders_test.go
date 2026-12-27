package collect_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An order Event of the tracker is an ordinary Event (ADR 0355): the shop's server reports Orders.

func browserOrder(action string, props collectapi.JSONObject) collectapi.CollectEventInput {
	return collectapi.CollectEventInput{VisitorID: "v-1", Action: action, Properties: collectapi.NewOptNilJSONObject(props)}
}

func TestAnOrderEventOfTheTrackerIsAnEventAndNoOrder(t *testing.T) {
	env := testhelper.Setup(t)

	// The last one is no order Event of the spec: the tracker's properties are kept as sent, unread.
	// test writes: collecting the order Events is the operation under test: they are asserted to be recorded as sent
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		browserOrder("Order Completed", collectapi.JSONObject{"order_id": jx.Raw(`"T-1"`), "total": jx.Raw("9.99"), "currency": jx.Raw(`"USD"`)}),
		browserOrder("Order Refunded", collectapi.JSONObject{"order_id": jx.Raw(`"T-1"`), "total": jx.Raw("9.99")}),
		browserOrder("Order Completed", collectapi.JSONObject{"order_id": jx.Raw("17"), "total": jx.Raw(`"a lot"`)}),
	}})

	require.NoError(t, err)
	recorded := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	assert.Equal(t, []string{"Order Completed", "Order Refunded", "Order Completed"},
		lo.Map(recorded, func(e *events.CollectedEvent, _ int) string { return e.Action }))
	assert.Equal(t, map[string]any{"order_id": float64(17), "total": "a lot"}, recorded[2].Properties)
	orderJobs := env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind())
	assert.Empty(t, orderJobs)
	reported, err := env.DB.Scoped(fixtures.AcmeID).Order().Query().Where(order.OrderID("T-1")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, reported)
}

// The shop's server reports an Order in its own amount, whatever the browser said of it before.
func TestTheServersOrderIsAcceptedAfterTheTrackersEventOfTheSameOrder(t *testing.T) {
	env := testhelper.Setup(t)
	browser := browserOrder("Order Completed", collectapi.JSONObject{"order_id": jx.Raw(`"T-1"`), "total": jx.Raw("9.99"), "currency": jx.Raw(`"USD"`)})
	// test writes: the tracker's Event of the order comes first: the state the server's report is asserted over
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{browser}})
	require.NoError(t, err)

	// test writes: the server's report of the order is the operation asserted to be accepted
	err = testhelper.RecordEvents(t.Context(), env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectID: externalapi.NewOptNilString("buyer"), Action: "Order Completed",
		Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"order_id": jx.Raw(`"T-1"`), "total": jx.Raw("25"), "currency": jx.Raw(`"USD"`),
		}),
	}}})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	acme := env.DB.Scoped(fixtures.AcmeID)
	reported, err := acme.Order().Query().Where(order.OrderID("T-1")).Only(t.Context())
	require.NoError(t, err)
	purchase, err := acme.OrderMovement().Query().Where(ordermovement.OrderID(reported.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "25", purchase.Change.String())
}
