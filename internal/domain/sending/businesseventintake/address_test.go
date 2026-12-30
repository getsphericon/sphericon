package businesseventintake_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The key of an address names its Connection (or the subscription it belongs to) with nothing beside it,
// and a key nothing holds is no hook, the address of a Connection's id among them.
func TestTheKeyAloneNamesTheConnection(t *testing.T) {
	response := &integrationv1.VerifyCallbackResponse{Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
		}))
	for path, want := range map[string]int{
		// The adapter was asked, and its refusal is the answer.
		"/hooks/connections/fixture-order-key": http.StatusForbidden,
		"/hooks/connections/unknown-key":       http.StatusNotFound,
		"/hooks/connections/985007":            http.StatusNotFound,
		// An Ingest hook serves no Connection's key.
		"/hooks/fixture-order-key": http.StatusNotFound,
	} {
		// test writes: nothing is recorded: every callback is refused
		answered := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(`{}`)))

		assert.Equal(t, want, answered.Code, path)
	}
}
