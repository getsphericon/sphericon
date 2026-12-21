package callbackinterpretation_test

import (
	"fmt"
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
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// A delivery that arrives keeps the digest of its customer's email beside its order while it waits
// (ADR 0337): the paused fixture store keeps it waiting.
func TestAnArrivingStoreOrderKeepsTheDigestOfItsCustomer(t *testing.T) {
	hook, err := url.Parse(fmt.Sprintf("https://app.example.com/hooks/events/%d/fixture-order-key", fixtures.ConnectionAcmeSubscribedShopifyID))
	require.NoError(t, err)
	const customer = "buyer@example.com"
	order := &integrationv1.Order{
		ExternalId: "fixture-order-digest", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "5.00", Email: customer,
	}
	response := &integrationv1.VerifyCallbackResponse{
		Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{
			DeliveryId: "order-digest", Operations: []*integrationv1.EventSourceResult{{Operation: &integrationv1.EventSourceResult_Order{Order: order}}},
		}},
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
	// The digest of buyer@example.com in Acme (Workspace 1), as ordercustomer's tests pin it.
	want := "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8"
	assert.Equal(t, storeorderprocessing.Pending, kept.ProcessingState)
	assert.Equal(t, []string{want}, kept.CustomerEmailHashes)
}
