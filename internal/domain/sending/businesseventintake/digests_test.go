package businesseventintake_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// A delivery that arrives keeps the digest of each name it gives a person beside its operations while it
// waits (ADR 0337), once however often it repeats: the paused fixture store keeps it waiting.
func TestAnArrivingDeliveryKeepsTheDigestsOfThePeopleItNames(t *testing.T) {
	hook, err := url.Parse("https://app.example.com/hooks/connections/fixture-order-key")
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
	registry := integrationexecutor.NewRegistry()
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
	kept, err := scoped.New(env.DB, fixtures.AcmeID).BusinessEventDelivery().Query().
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

// A line's quantity is a decimal string in the contract, and the app keeps a fraction as the number
// it is, for Conditions and templates to compare.
func TestAFractionOfAUnitIsKeptAsTheLinesQuantity(t *testing.T) {
	hook, err := url.Parse("https://app.example.com/hooks/connections/fixture-order-key")
	require.NoError(t, err)
	response := &integrationv1.VerifyCallbackResponse{
		Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{
			DeliveryId: "half-a-unit", Operations: []*integrationv1.EventSourceResult{
				{Operation: &integrationv1.EventSourceResult_Order{Order: &integrationv1.Order{
					ExternalId: "fixture-order-half", OccurredAt: "2026-12-01T10:00:00Z", UpdatedAt: "2026-12-01T10:00:00Z",
					Currency: "USD", Total: "5.00", Email: fixtures.ContactAliceEmail,
					Lines: []*integrationv1.OrderLine{{ProductId: "cheese", Name: "Cheese", Quantity: "0.5", UnitPrice: "10.00"}},
				}}},
			},
		}},
	}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS(hook.Host)
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
		}))
	// test writes: the fixture store is paused; its owner resumes it, so the delivery is processed.
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeSubscribedShopifyID),
	})
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hook.Path,
		strings.NewReader(`{"admin_graphql_api_id":"gid://shopify/Order/8"}`))
	req.Header.Set("X-Shopify-Topic", "orders/paid")

	// test writes: the store's delivery is the intake under test.
	posted := env.Serve(req)
	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{})

	recorded, err := scoped.New(env.DB, fixtures.AcmeID).Order().Query().Where(order.OrderIDHasSuffix("fixture-order-half")).Only(t.Context())
	require.NoError(t, err)
	quantities := lo.Map(recorded.Lines, func(line map[string]any, _ int) string { return fmt.Sprint(line["quantity"]) })
	assert.Equal(t, []string{"0.5"}, quantities)
}
