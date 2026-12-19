package callbackinterpretation_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The order hook takes a verified result only as the orders case with exactly one order: any other
// case, and an orders case of zero or two orders, is unreadable, and the store records nothing.
func TestTheOrderHookRefusesAResultOfAnotherKindOrAnotherCountOfOrders(t *testing.T) {
	challenge := &integrationv1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"}
	for name, response := range map[string]*integrationv1.VerifyCallbackResponse{
		"no result":         {},
		"no orders":         {Result: &integrationv1.VerifyCallbackResponse_Orders{Orders: &integrationv1.Orders{}}},
		"two orders":        {Result: &integrationv1.VerifyCallbackResponse_Orders{Orders: &integrationv1.Orders{Orders: []*integrationv1.Order{{}, {}}}}},
		"delivery notices":  {Result: &integrationv1.VerifyCallbackResponse_Notices{Notices: &integrationv1.DeliveryNotices{Notices: []*integrationv1.DeliveryNotice{{}}}}},
		"SMS updates":       {Result: &integrationv1.VerifyCallbackResponse_SmsUpdates{SmsUpdates: &integrationv1.SMSUpdates{Updates: []*integrationv1.SMSUpdate{{}}}}},
		"acknowledged ping": {Result: &integrationv1.VerifyCallbackResponse_Challenge{Challenge: challenge}, Acknowledgement: challenge},
	} {
		t.Run(name, func(t *testing.T) {
			response.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(shopify.New(nil)))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(verifiedAs{Executor: registry, response: response}),
				testhelper.WithConfig(func(cfg *config.Config) {
					cfg.AppURL = origin.HTTPS("app.example.com")
					cfg.ShopifyClientID, cfg.ShopifyClientSecret = "fixture-app", "fixture-app-secret"
				}))

			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/orders/985007/fixture-order-key",
				strings.NewReader(`{"admin_graphql_api_id":"gid://shopify/Order/42"}`))
			req.Header.Set("X-Shopify-Topic", "orders/paid")
			req.Header.Set("X-Shopify-Event-Id", "fixture-event")
			// test writes: the store's delivery would record its paid order.
			posted := env.Serve(req)

			require.Equal(t, http.StatusInternalServerError, posted.Code, posted.Body.String())
			history, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteConnectionsListStoreOrderEvents(t.Context(),
				siteapi.SiteConnectionsListStoreOrderEventsParams{
					WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
					ID:          testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeSubscribedShopifyID),
				})
			require.NoError(t, err)
			require.Empty(t, history.Items)
		})
	}
}
