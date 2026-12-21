package callbackinterpretation_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// A delivery that arrives keeps the digest of its customer's email beside its order while it waits
// (ADR 0337): the paused fixture store keeps it waiting.
func TestAnArrivingStoreOrderKeepsTheDigestOfItsCustomer(t *testing.T) {
	hook, err := url.Parse(fixtures.ConnectionAcmeSubscribedShopifyOrderSubscriptionURL)
	require.NoError(t, err)
	const customer = "buyer@example.com"
	response := &integrationv1.VerifyCallbackResponse{
		Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &integrationv1.VerifyCallbackResponse_Orders{Orders: &integrationv1.Orders{Orders: []*integrationv1.Order{{
			ExternalId: "fixture-order-digest", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "5.00", Email: customer,
		}}}},
	}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(verifiedAs{Registry: registry, response: response}),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS(hook.Host)
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
		}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hook.Path,
		strings.NewReader(`{"admin_graphql_api_id":"gid://shopify/Order/7"}`))
	req.Header.Set("X-Shopify-Topic", "orders/paid")

	// test writes: the store's delivery is the intake under test.
	posted := env.Serve(req)

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	kept, err := env.DB.Scoped(fixtures.AcmeID).StoreOrderEvent().Query().
		Where(storeorderevent.ConnectionID(fixtures.ConnectionAcmeSubscribedShopifyID)).Only(t.Context())
	require.NoError(t, err)
	want := callbackinterpretation.CustomerHash(fixtures.AcmeID, customer)
	assert.Equal(t, storeorderprocessing.Pending, kept.ProcessingState)
	assert.Equal(t, &want, kept.CustomerEmailHash)
}

// The digest names the address in its Email case and in its Workspace: another case of it hashes the
// same, the same address in another Workspace apart, and what is no address has none.
func TestTheCustomerDigestIsOfTheAddressInItsWorkspace(t *testing.T) {
	acme := callbackinterpretation.CustomerHash(fixtures.AcmeID, "buyer@example.com")
	padded := callbackinterpretation.CustomerHash(fixtures.AcmeID, " buyer@EXAMPLE.com ")
	globex := callbackinterpretation.CustomerHash(fixtures.GlobexID, "buyer@example.com")
	none := callbackinterpretation.CustomerHash(fixtures.AcmeID, "not an address")

	assert.Equal(t, acme, padded)
	assert.NotEqual(t, acme, globex)
	assert.Empty(t, none)
}
