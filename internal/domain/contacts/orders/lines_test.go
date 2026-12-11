package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// The lines of an Order (ADR 0162): copies of the `products` of its latest accepted Order Completed
// or Order Updated in source order, the restatement that rebuilds the Movements picks them. Souk's
// orders are sent as the consumer hands them over, dated by Report days back.

// withProducts is an order Event's properties in USD with its products.
func withProducts(orderID string, total float64, products any) map[string]any {
	props := usd(orderID, total)
	props["products"] = products
	return props
}

// skus reads the lines Souk's Order orderID keeps as their skus, in the order they are kept.
func (s *soukShop) skus(orderID string) []string {
	s.t.Helper()
	ord, err := s.env.DB.Scoped(fixtures.SoukID).Order().Query().Where(order.OrderID(orderID)).Only(s.t.Context())
	require.NoError(s.t, err)
	skus := make([]string, 0, len(ord.Lines))
	for _, line := range ord.Lines {
		skus = append(skus, line["sku"].(string))
	}
	return skus
}

func TestAnOrderKeepsTheLinesOfItsCompletionInSourceOrderAndOnlyTheEightKeys(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, withProducts("L-1", 100, []any{
		map[string]any{"product_id": "p1", "sku": "S2", "name": "Mug", "category": "Home", "brand": "Acme", "variant": "red",
			"quantity": 2.0, "price": 10.5, "url": "https://example.com/mug", "coupon": "SECRET"},
		map[string]any{"sku": "S1"},
	}))

	ord, err := s.env.DB.Scoped(fixtures.SoukID).Order().Query().Where(order.OrderID("L-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []map[string]any{
		{"product_id": "p1", "sku": "S2", "name": "Mug", "category": "Home", "brand": "Acme", "variant": "red", "quantity": 2.0, "price": 10.5},
		{"sku": "S1"},
	}, ord.Lines)
}

func TestAMalformedProductIsSkippedAndTheOtherLinesKept(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, withProducts("L-1", 100, []any{
		"text", 7.0, nil, map[string]any{}, map[string]any{"unknown": "x"}, map[string]any{"sku": "S1", "name": []any{"no"}},
	}))

	assert.Equal(t, []string{"S1"}, s.skus("L-1"))
	assert.EqualValues(t, 10000, s.week().Current.Total, "the Event is accepted")
}

func TestAnUpdateReplacesTheLinesAndOneWithoutProductsLeavesThem(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}, map[string]any{"sku": "B"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))
	afterUpdate := s.skus("L-1")
	s.send(1, orders.ActionUpdated, usd("L-1", 90))

	assert.Equal(t, []string{"B"}, afterUpdate, "the removed product is gone")
	assert.Equal(t, []string{"B"}, s.skus("L-1"), "an Update that names no products says nothing of them")
}

func TestAnOlderUpdateArrivingLaterLeavesTheNewerLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(4, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "C"}}))
	s.send(3, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))

	assert.Equal(t, []string{"C"}, s.skus("L-1"))
}

func TestAnUpdateHeldBeforeItsCompletionKeepsItsProducts(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "NEW", "quantity": 2.0}}))
	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "OLD"}}))

	assert.Equal(t, []string{"NEW"}, s.skus("L-1"), "the held Update is the later one in source order")
}

func TestAnUpdateHeldBeforeItsCompletionThatIsOlderLeavesTheCompletionsLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(4, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "EARLY"}}))
	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "DONE"}}))

	assert.Equal(t, []string{"DONE"}, s.skus("L-1"))
}

func TestARefundAndACancellationLeaveTheLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionRefunded, withProducts("L-1", 10, []any{map[string]any{"sku": "OTHER"}}))
	s.send(1, orders.ActionCancelled, map[string]any{"order_id": "L-1", "products": []any{map[string]any{"sku": "OTHER"}}})

	assert.Equal(t, []string{"A"}, s.skus("L-1"))
}

func TestAnUpdateInAnotherCurrencyThanItsOrderLeavesTheLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(1, orders.ActionUpdated, map[string]any{
		"order_id": "L-1", "total": 90.0, "currency": "EUR", "products": []any{map[string]any{"sku": "B"}},
	})

	assert.Equal(t, []string{"A"}, s.skus("L-1"))
}

func TestARedeliveredEventKeepsTheLinesAsTheyWere(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))
	s.redeliver()

	assert.Equal(t, []string{"B"}, s.skus("L-1"))
}

func TestAnOrderCompletedWithoutProductsHasNoLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, usd("L-1", 100))

	assert.Empty(t, s.skus("L-1"))
}
