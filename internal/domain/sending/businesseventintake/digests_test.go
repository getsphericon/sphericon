package businesseventintake_test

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
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// A delivery that arrives keeps the digest of each name it gives a person beside its operations while it
// waits (ADR 0337), once however often it repeats: the paused fixture store keeps it waiting.
func TestAnArrivingDeliveryKeepsTheDigestsOfThePeopleItNames(t *testing.T) {
	hook, err := url.Parse(fmt.Sprintf("https://app.example.com/hooks/events/%d/fixture-order-key", fixtures.ConnectionAcmeSubscribedShopifyID))
	require.NoError(t, err)
	response := &integrationv1.VerifyCallbackResponse{
		Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{
			DeliveryId: "person-digests", Operations: []*integrationv1.EventSourceResult{
				{Operation: &integrationv1.EventSourceResult_Order{Order: &integrationv1.Order{
					ExternalId: "fixture-order-digest", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "5.00", Email: "buyer@example.com",
				}}},
				{UserId: "buyer-7", Operation: &integrationv1.EventSourceResult_Identify{Identify: &integrationv1.EventSourceIdentify{
					TraitsJson: []byte(`{"email":"Buyer@example.com","phone":"+14155550107"}`),
				}}},
				{Phone: "+14155550107", Operation: &integrationv1.EventSourceResult_Track{Track: &integrationv1.EventSourceTrack{Action: "Ticket Closed"}}},
			},
		}},
	}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}),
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
	kept, err := env.DB.Scoped(fixtures.AcmeID).BusinessEventDelivery().Query().
		Where(businesseventdelivery.ConnectionID(fixtures.ConnectionAcmeSubscribedShopifyID)).Only(t.Context())
	require.NoError(t, err)
	// The digests in Acme (Workspace 1) of buyer@example.com, as deliveryperson's tests pin it, buyer-7 and +14155550107.
	want := []string{
		"957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8",
		"8df38a75a5f15e4e8393acf705181024911edd89c898f0354919630eb9b80a59",
		"44c6c44f0b21dd8d69f6346ca6a1238de2fda070547079ec3e43d5dc22d8990b",
	}
	assert.Equal(t, businesseventprocessing.Pending, kept.ProcessingState)
	assert.Equal(t, want, kept.PersonDigests)
}
