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
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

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
	// The digest of buyer@example.com in Acme (Workspace 1), as ordercustomer's tests pin it.
	want := "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8"
	assert.Equal(t, storeorderprocessing.Pending, kept.ProcessingState)
	assert.Equal(t, &want, kept.CustomerEmailHash)
}

// Forgetting the customer clears the email and any field the build does not know, and keeps the
// order's id, amounts and lines.
func TestForgettingTheCustomerKeepsTheOrderWithoutThem(t *testing.T) {
	line := &integrationv1.OrderLine{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}
	body, err := proto.Marshal(&integrationv1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*integrationv1.OrderLine{line}, Email: "buyer@example.com",
	})
	require.NoError(t, err)
	// A field a later contract may add, say the customer's name.
	body = protowire.AppendString(protowire.AppendTag(body, 99, protowire.BytesType), "Buyer Name")

	forgotten, ok := callbackinterpretation.ForgetCustomer(body)

	require.True(t, ok)
	var kept integrationv1.Order
	require.NoError(t, proto.Unmarshal(forgotten, &kept))
	want := &integrationv1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*integrationv1.OrderLine{{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}},
	}
	same := proto.Equal(want, &kept)
	assert.True(t, same, "kept %v", &kept)
	assert.Empty(t, kept.ProtoReflect().GetUnknown())
}

// A body that does not read cannot be kept field by field.
func TestABodyThatDoesNotReadCannotBeForgottenFieldByField(t *testing.T) {
	_, ok := callbackinterpretation.ForgetCustomer([]byte{0xff})

	assert.False(t, ok)
}
