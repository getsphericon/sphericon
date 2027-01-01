package orders_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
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
	ord, err := scoped.New(s.env.DB, fixtures.SoukID).Order().Query().Where(order.OrderID(orderID)).Only(s.t.Context())
	require.NoError(s.t, err)
	skus := make([]string, 0, len(ord.Lines))
	for _, line := range ord.Lines {
		skus = append(skus, line["sku"].(string))
	}
	return skus
}

func TestAnOrderKeepsTheLinesOfItsCompletionInSourceOrderAndOnlyTheKeysOfALine(t *testing.T) {
	s := newSoukShop(t)
	kept := lo.SliceToMap(conditiontree.LineKeys, func(key conditiontree.LineKey) (string, any) { return string(key), "v-" + string(key) })
	product := lo.Assign(kept, map[string]any{"url": "https://example.com/mug", "coupon": "SECRET"})

	s.send(1, orders.ActionCompleted, withProducts("L-1", 100, []any{product, map[string]any{"sku": "S1"}}))

	ord, err := scoped.New(s.env.DB, fixtures.SoukID).Order().Query().Where(order.OrderID("L-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []map[string]any{kept, {"sku": "S1"}}, ord.Lines)
}

func TestAMalformedProductIsSkippedAndTheOtherLinesKept(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, withProducts("L-1", 100, []any{
		"text", 7.0, nil, map[string]any{}, map[string]any{"unknown": "x"}, map[string]any{"sku": "S1", "name": []any{"no"}},
	}))

	skus := s.skus("L-1")
	week := s.week()
	assert.Equal(t, []string{"S1"}, skus)
	assert.Equal(t, testhelper.USD("100.00"), week.Current.Total, "the Event is accepted")
}

func TestAnUpdateReplacesTheLinesAndOneWithoutProductsLeavesThem(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}, map[string]any{"sku": "B"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))
	afterUpdate := s.skus("L-1")
	s.send(1, orders.ActionUpdated, usd("L-1", 90))

	assert.Equal(t, []string{"B"}, afterUpdate, "the removed product is gone")
	skus := s.skus("L-1")
	assert.Equal(t, []string{"B"}, skus, "an Update that names no products says nothing of them")
}

func TestAnOlderUpdateArrivingLaterLeavesTheNewerLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(4, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "C"}}))
	s.send(3, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))

	skus := s.skus("L-1")
	assert.Equal(t, []string{"C"}, skus)
}

func TestAnUpdateHeldBeforeItsCompletionKeepsItsProducts(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "NEW", "quantity": 2.0}}))
	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "OLD"}}))

	skus := s.skus("L-1")
	assert.Equal(t, []string{"NEW"}, skus, "the held Update is the later one in source order")
}

func TestAnUpdateHeldBeforeItsCompletionThatIsOlderLeavesTheCompletionsLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(4, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "EARLY"}}))
	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "DONE"}}))

	skus := s.skus("L-1")
	assert.Equal(t, []string{"DONE"}, skus)
}

func TestARefundAndACancellationLeaveTheLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionRefunded, withProducts("L-1", 10, []any{map[string]any{"sku": "OTHER"}}))
	s.send(1, orders.ActionCancelled, map[string]any{"order_id": "L-1", "products": []any{map[string]any{"sku": "OTHER"}}})

	skus := s.skus("L-1")
	assert.Equal(t, []string{"A"}, skus)
}

func TestAnUpdateInAnotherCurrencyThanItsOrderLeavesTheLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(1, orders.ActionUpdated, map[string]any{
		"order_id": "L-1", "total": 90.0, "currency": "EUR", "products": []any{map[string]any{"sku": "B"}},
	})

	skus := s.skus("L-1")
	assert.Equal(t, []string{"A"}, skus)
}

func TestARedeliveredEventKeepsTheLinesAsTheyWere(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, withProducts("L-1", 100, []any{map[string]any{"sku": "A"}}))
	s.send(2, orders.ActionUpdated, withProducts("L-1", 100, []any{map[string]any{"sku": "B"}}))
	s.redeliver()

	skus := s.skus("L-1")
	assert.Equal(t, []string{"B"}, skus)
}

func TestAnOrderCompletedWithoutProductsHasNoLines(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, usd("L-1", 100))

	skus := s.skus("L-1")
	assert.Empty(t, skus)
}
