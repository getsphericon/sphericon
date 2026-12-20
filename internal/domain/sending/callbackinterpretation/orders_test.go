package callbackinterpretation_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	hook, err := url.Parse(fixtures.ConnectionAcmeSubscribedShopifyOrderSubscriptionURL)
	require.NoError(t, err)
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
					cfg.AppURL = origin.HTTPS(hook.Host)
					cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
				}))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			store := siteapi.SiteConnectionsSetPauseParams{
				WorkspaceId:  testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
				ConnectionId: testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeSubscribedShopifyID),
			}
			// test writes: the fixture store stays paused so that no other test's sweep of the subscribed stores
			// reconciles it; resumed, it records an order the hook accepts, so the history below can show one.
			_, err := owner.SiteConnectionsSetPause(t.Context(), &siteapi.SetConnectionPauseInput{Paused: false}, store)
			require.NoError(t, err)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hook.Path,
				strings.NewReader(`{"admin_graphql_api_id":"gid://shopify/Order/42"}`))
			req.Header.Set("X-Shopify-Topic", "orders/paid")
			req.Header.Set("X-Shopify-Event-Id", "fixture-event")
			// test writes: the store's delivery would record its paid order.
			posted := env.Serve(req)

			require.Equal(t, http.StatusInternalServerError, posted.Code, posted.Body.String())
			var problem struct {
				Detail string `json:"detail"`
			}
			require.NoError(t, json.Unmarshal(posted.Body.Bytes(), &problem))
			require.Equal(t, "the request could not be read", problem.Detail)
			history, err := owner.SiteConnectionsListStoreOrderEvents(t.Context(),
				siteapi.SiteConnectionsListStoreOrderEventsParams{WorkspaceId: store.WorkspaceId, ConnectionId: store.ConnectionId})
			require.NoError(t, err)
			require.Empty(t, history.Items)
		})
	}
}
