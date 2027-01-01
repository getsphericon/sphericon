package orders_test

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An accepted financial identity must be repeated with its lines (ADR 0249): a repeat that names
// other products is a conflict, one that says nothing of products agrees with any. Acme's
// fixture-order-lines was accepted with one product A of quantity 1, and its Order Updated
// lines-update with one product B; fixture-order-1 was accepted with no products.

// accept hands an order Event of Acme to the intake as the external API does and answers what the
// intake said, with extra beside the Event's order_id, total and currency. A non-empty dedupID is
// the client ID of the Event's identity.
func accept(t *testing.T, env *testhelper.TestEnv, action, orderID, dedupID string, extra map[string]any) error {
	t.Helper()
	props := map[string]any{"order_id": orderID, "total": json.Number("10"), "currency": "USD"}
	if orderID == "fixture-order-1" {
		props["total"] = json.Number("49.99")
	}
	maps.Copy(props, extra)
	ev := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, SubjectID: "lines-buyer", Action: action, Properties: props, DedupID: dedupID}
	m := testhelper.Module[*orders.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)
	return env.Bus.WithinScopedTx(t.Context(), scope, func(ts *scoped.Scoped) error {
		// test writes: the intake is the operation under test: every caller asserts that it accepts the repeat or refuses it
		_, err := m.AcceptIn(t.Context(), ts, ev, func(context.Context) error { return nil })
		return err
	})
}

func product(sku string, quantity any) map[string]any {
	return map[string]any{"sku": sku, "quantity": quantity}
}

// products is the properties of an Event that sends the list.
func products(list any) map[string]any { return map[string]any{"products": list} }

func TestARepeatThatAgreesOnItsLinesIsAcceptedAndPublishesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	for name, extra := range map[string]map[string]any{
		"identical":                  products([]any{product("A", json.Number("1"))}),
		"no products":                nil,
		"a float for an integer":     products([]any{product("A", 1.0)}),
		"a decimal for an integer":   products([]any{product("A", json.Number("1.0"))}),
		"an exponent for an integer": products([]any{product("A", json.Number("10e-1"))}),
		"keys that are not kept":     products([]any{map[string]any{"sku": "A", "quantity": 1.0, "note": "gift"}}),
		"a product that is dropped":  products([]any{product("A", 1.0), "not a product"}),
		"a text is no claim":         products("A"),
		"null is no claim":           products(nil),
	} {
		err := accept(t, env, orders.ActionCompleted, "fixture-order-lines", "", extra)
		require.NoError(t, err, name)
	}

	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected, "a repeat is not published")
}

func TestARepeatWithOtherLinesIsRefusedAsAConflictThatSaysSo(t *testing.T) {
	env := testhelper.Setup(t)

	for name, extra := range map[string]map[string]any{
		"other products":           products([]any{product("B", 1.0)}),
		"another quantity":         products([]any{product("A", 2.0)}),
		"a quantity beyond reach":  products([]any{product("A", json.Number("1e99999999999999999999"))}),
		"a huge exponent":          products([]any{product("A", json.Number("1e999999"))}),
		"a text for a number":      products([]any{product("A", "1")}),
		"an extra line":            products([]any{product("A", 1.0), product("A", 1.0)}),
		"an empty list":            products([]any{}),
		"a list that held no line": products([]any{"not a product"}),
	} {
		err := accept(t, env, orders.ActionCompleted, "fixture-order-lines", "", extra)
		require.ErrorIs(t, err, events.ErrRejected, name)
		require.ErrorContains(t, err, "its lines differ", name)
	}

	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected, "a refused repeat is not published")
}

func TestARepeatWithProductsWhereTheFirstHadNoneIsAcceptedAndTheOrderKeepsNoLines(t *testing.T) {
	env := testhelper.Setup(t)

	err := accept(t, env, orders.ActionCompleted, "fixture-order-1", "", products([]any{product("A", 1.0)}))

	require.NoError(t, err)
	ord, err := scoped.New(env.DB, fixtures.AcmeID).Order().Query().Where(order.OrderID("fixture-order-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Empty(t, ord.Lines)
}

func TestARepeatedUpdateRepeatsItsLinesAndACompletionIsComparedWithItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	a, b := products([]any{product("A", 1.0)}), products([]any{map[string]any{"sku": "B"}})

	updateRepeated := accept(t, env, orders.ActionUpdated, "fixture-order-lines", "lines-update", b)
	updateOther := accept(t, env, orders.ActionUpdated, "fixture-order-lines", "lines-update", a)
	completionRepeated := accept(t, env, orders.ActionCompleted, "fixture-order-lines", "", a)
	completionWithUpdates := accept(t, env, orders.ActionCompleted, "fixture-order-lines", "", b)

	require.NoError(t, updateRepeated, "the update repeated")
	require.ErrorIs(t, updateOther, events.ErrRejected, "the update with other lines")
	require.NoError(t, completionRepeated, "the completion repeated after an update")
	require.ErrorIs(t, completionWithUpdates, events.ErrRejected, "the completion with the update's lines")
}
