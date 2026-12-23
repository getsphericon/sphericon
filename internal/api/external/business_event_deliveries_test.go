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

func TestExternalBusinessEventDeliveriesAreListedReadAndRetried(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()
	failedID := entityIDString(fixtures.BusinessEventDeliveryAcmeFailedID)
	appliedID := entityIDString(fixtures.BusinessEventDeliveryAcmeAppliedID)

	// The Connection's deliveries, newest first, with the exact total.
	list, err := c.BusinessEventDeliveriesList(ctx, externalapi.BusinessEventDeliveriesListParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID)})
	require.NoError(t, err)
	ids := lo.Map(list.Items, func(it externalapi.BusinessEventDeliveryResource, _ int) externalapi.EntityID { return it.ID })
	assert.Equal(t, []externalapi.EntityID{failedID, appliedID}, ids)
	assert.EqualValues(t, 2, list.TotalItems)

	// One delivery at its own address.
	got, err := c.BusinessEventDeliveriesGet(ctx, externalapi.BusinessEventDeliveriesGetParams{BusinessEventDeliveryID: failedID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BusinessEventDeliveryOutcomeFailed, got.Outcome)

	// test writes: retrying the failed delivery requeues it.
	retried, err := c.BusinessEventDeliveriesRetry(ctx, externalapi.BusinessEventDeliveriesRetryParams{BusinessEventDeliveryID: failedID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BusinessEventDeliveryOutcomePending, retried.Outcome)

	// test writes: a delivery that is no longer failed is refused.
	_, err = c.BusinessEventDeliveriesRetry(ctx, externalapi.BusinessEventDeliveriesRetryParams{BusinessEventDeliveryID: failedID})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	_, err = c.BusinessEventDeliveriesRetry(ctx, externalapi.BusinessEventDeliveriesRetryParams{BusinessEventDeliveryID: appliedID})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}
