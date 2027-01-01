package hooks_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getsphericon/integrations/catalog"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// checkedAddress is what a GET to an email Integration's hook gets when the adapter answers it with challenge.
func checkedAddress(t *testing.T, challenge *integrationv1.CallbackChallenge) (*testhelper.TestEnv, *httptest.ResponseRecorder) {
	t.Helper()
	registry, err := catalog.New(catalog.Options{})
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: &integrationv1.VerifyCallbackResponse{
		Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result:  &integrationv1.VerifyCallbackResponse_Challenge{Challenge: challenge},
	}}))
	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.HookEndpoint.Link(fixtures.IntegrationAcmePostmarkIngestKey).String(), nil))
	return env, rec
}

// A Provider may check an email Integration's address with a GET before it saves the webhook: the
// adapter's answer is served and nothing is recorded.
func TestAnEmailHookAnswersItsAdaptersChallenge(t *testing.T) {
	for name, challenge := range map[string]*integrationv1.CallbackChallenge{
		"with no body": {},
		"with a body":  {Body: []byte("token"), ContentType: "text/plain"},
	} {
		t.Run(name, func(t *testing.T) {
			env, rec := checkedAddress(t, challenge)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, string(challenge.GetBody()), rec.Body.String())
			queued := env.QueuedEvents(t, deliveryNames...)
			assert.Empty(t, queued)
		})
	}
}

func TestAnEmailHookServesNoPageOrRedirectionOfItsAdapter(t *testing.T) {
	for name, challenge := range map[string]*integrationv1.CallbackChallenge{
		"page":        {Body: []byte("<p>"), ContentType: "text/html"},
		"redirection": {StatusCode: http.StatusFound},
	} {
		t.Run(name, func(t *testing.T) {
			_, rec := checkedAddress(t, challenge)

			assert.Equal(t, http.StatusInternalServerError, rec.Code)
		})
	}
}

func TestAnEmailHookRefusesAGetItsAdapterDoesNotKnow(t *testing.T) {
	env := setupHooks(t)

	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.HookEndpoint.Link(fixtures.IntegrationAcmePostmarkIngestKey).String(), nil))

	assert.Equal(t, http.StatusForbidden, rec.Code)
}
