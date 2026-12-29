package site_test

import (
	"cmp"
	"fmt"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// shopifyOrders is the orders a fixture store's Admin API answers for: a webhook only names its order, which the
// app then reads.
type shopifyOrders struct {
	mu    sync.Mutex
	nodes map[string]string
	// currency is the currency the store's webhooks report next, USD when empty.
	currency string
}

// shopifyOrderNode is a paid order as the Admin API answers it.
func shopifyOrderNode(id, processedAt, updatedAt, email, total string) string {
	return fmt.Sprintf(`{"id":%q,"processedAt":%q,"updatedAt":%q,"displayFinancialStatus":"PAID","email":%q,`+
		`"totalReceivedSet":{"shopMoney":{"amount":%q,"currencyCode":"USD"}},"lineItems":{"nodes":[]}}`,
		"gid://shopify/Order/"+id, processedAt, updatedAt, email, total)
}

// reply answers the read of one order, named by its global id.
func (o *shopifyOrders) reply(response *httptest.ResponseRecorder, id string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	node, found := o.nodes[id]
	if !found {
		node = "null"
	}
	_, err := fmt.Fprintf(response, `{"data":{"order":%s}}`, node)
	return err
}

// post delivers the signed webhook of a paid order, which the store answers for from now on. Another total is
// another change of the order, so it has another updated_at and is another delivery.
func (o *shopifyOrders) post(t *testing.T, env *testhelper.TestEnv, path, orderID, shop, total, at, customer string, authentic bool) int {
	t.Helper()
	secret := shopifyFixtureSecret
	if !authentic {
		secret = "fixture-invalid-signing-secret"
	}
	processed, err := time.Parse(time.RFC3339, at)
	require.NoError(t, err)
	amount, err := strconv.ParseFloat(total, 64)
	require.NoError(t, err)
	updatedAt := processed.Add(time.Duration(amount) * time.Second).Format(time.RFC3339)
	if authentic && shop == shopifyFixtureShop {
		o.mu.Lock()
		if o.nodes == nil {
			o.nodes = map[string]string{}
		}
		node := shopifyOrderNode(orderID, at, updatedAt, customer, total)
		o.nodes["gid://shopify/Order/"+orderID] = strings.ReplaceAll(node, `"USD"`, strconv.Quote(cmp.Or(o.currency, "USD")))
		o.mu.Unlock()
	}
	req := integrationstest.ShopifyPaidOrder(t.Context(), path, secret, shop, orderID, updatedAt)
	// test writes: deliveries attempt to record the claimed purchase.
	return env.Serve(req).Code
}
