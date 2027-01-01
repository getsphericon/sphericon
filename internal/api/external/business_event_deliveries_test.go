package external_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Connection's deliveries, newest first, with the exact total.
func TestExternalBusinessEventDeliveriesAreListedNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	params := externalapi.BusinessEventDeliveriesListParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID)}

	list, err := manager.BusinessEventDeliveriesList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(list.Items, func(it externalapi.BusinessEventDeliveryResource, _ int) externalapi.EntityID { return it.ID })
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.BusinessEventDeliveryAcmeFailedID), entityIDString(fixtures.BusinessEventDeliveryAcmeAppliedID)}, ids)
	assert.Equal(t, int32(2), list.TotalItems)
}

func TestExternalBusinessEventDeliveryIsReadAtItsOwnAddress(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	params := externalapi.BusinessEventDeliveriesGetParams{BusinessEventDeliveryID: entityIDString(fixtures.BusinessEventDeliveryAcmeFailedID)}

	got, err := manager.BusinessEventDeliveriesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, params.BusinessEventDeliveryID, got.ID)
	assert.Equal(t, externalapi.BusinessEventDeliveryOutcomeFailed, got.Outcome)
}

func TestExternalFailedBusinessEventDeliveryIsRequeuedByARetry(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	params := externalapi.BusinessEventDeliveriesRetryParams{BusinessEventDeliveryID: entityIDString(fixtures.BusinessEventDeliveryAcmeFailedID)}

	retried, err := manager.BusinessEventDeliveriesRetry(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BusinessEventDeliveryOutcomePending, retried.Outcome)
	stored := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), fixtures.BusinessEventDeliveryAcmeFailedID)
	assert.Equal(t, businesseventprocessing.Pending, stored.ProcessingState)
}

// Only a failed delivery is retried.
func TestExternalBusinessEventDeliveryThatIsNotFailedIsNotRetried(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		workspaceID, deliveryID int64
	}{
		"an applied one": {fixtures.AcmeID, fixtures.BusinessEventDeliveryAcmeAppliedID},
		"a waiting one":  {fixtures.InitechID, fixtures.BusinessEventDeliveryErasableWaitingID},
	} {
		t.Run(name, func(t *testing.T) {
			manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeIntegrationsWrite))
			before := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), tc.deliveryID)

			_, err := manager.BusinessEventDeliveriesRetry(t.Context(), externalapi.BusinessEventDeliveriesRetryParams{BusinessEventDeliveryID: entityIDString(tc.deliveryID)})

			testhelper.ExternalRefusal(t, err, http.StatusConflict)
			after := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), tc.deliveryID)
			assert.Equal(t, before.ProcessingState, after.ProcessingState)
		})
	}
}
