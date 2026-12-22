package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalStoreOrderDeliveriesAreListedReadAndRetried(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()
	failedID := entityIDString(fixtures.StoreOrderEventAcmeFailedID)
	appliedID := entityIDString(fixtures.StoreOrderEventAcmeAppliedID)

	// test reads: the Connection's deliveries, newest first, with the exact total.
	list, err := c.StoreOrderDeliveriesList(ctx, externalapi.StoreOrderDeliveriesListParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID)})
	require.NoError(t, err)
	ids := lo.Map(list.Items, func(it externalapi.StoreOrderDeliveryResource, _ int) externalapi.EntityID { return it.ID })
	assert.Equal(t, []externalapi.EntityID{failedID, appliedID}, ids)
	assert.EqualValues(t, 2, list.TotalItems)

	// test reads: one delivery at its own address.
	got, err := c.StoreOrderDeliveriesGet(ctx, externalapi.StoreOrderDeliveriesGetParams{StoreOrderDeliveryID: failedID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.StoreOrderDeliveryOutcomeFailed, got.Outcome)

	// test writes: retrying the failed delivery requeues it.
	retried, err := c.StoreOrderDeliveriesRetry(ctx, externalapi.StoreOrderDeliveriesRetryParams{StoreOrderDeliveryID: failedID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.StoreOrderDeliveryOutcomePending, retried.Outcome)

	// test writes: a delivery that is no longer failed is refused.
	_, err = c.StoreOrderDeliveriesRetry(ctx, externalapi.StoreOrderDeliveriesRetryParams{StoreOrderDeliveryID: failedID})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	_, err = c.StoreOrderDeliveriesRetry(ctx, externalapi.StoreOrderDeliveriesRetryParams{StoreOrderDeliveryID: appliedID})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}
