package businesseventintake_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The direct hook accepts verified Business events and rejects unrelated receipt types.
func TestDirectBusinessHookRejectsUnrelatedVerifiedResults(t *testing.T) {
	hook, err := url.Parse("https://app.example.com/hooks/connections/fixture-order-key")
	require.NoError(t, err)
	for name, response := range map[string]*integrationv1.VerifyCallbackResponse{
		"no result": {},
		"a signature without the body": {SignedNonce: "token", Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{
			DeliveryId: "signed-elsewhere", Operations: []*integrationv1.EventSourceResult{{UserId: "u", Operation: &integrationv1.EventSourceResult_Track{Track: &integrationv1.EventSourceTrack{Action: "Ticket Closed"}}}},
		}}},
		"no operations":    {Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{}}},
		"delivery notices": {Result: &integrationv1.VerifyCallbackResponse_Notices{Notices: &integrationv1.DeliveryNotices{Notices: []*integrationv1.DeliveryNotice{{}}}}},
		"SMS updates":      {Result: &integrationv1.VerifyCallbackResponse_Sms{Sms: &integrationv1.SMSEvents{Updates: []*integrationv1.SMSUpdate{{}}}}},
	} {
		t.Run(name, func(t *testing.T) {
			response.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(shopify.New(nil)))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}),
				testhelper.WithConfig(func(cfg *config.Config) {
					cfg.AppURL = origin.HTTPS(hook.Host)
					cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
				}))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			store := siteapi.SiteConnectionsResumeParams{
				WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
				ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeSubscribedShopifyID),
			}
			// test writes: the fixture store stays paused so that no other test's sweep of the subscribed stores
			// reconciles it; resumed, it records an order the hook accepts, so the history below can show one.
			_, err := owner.SiteConnectionsResume(t.Context(), store)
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
			history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(),
				siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: store.WorkspaceID, ConnectionID: store.ConnectionID})
			require.NoError(t, err)
			require.Empty(t, history.Items)
		})
	}
}
