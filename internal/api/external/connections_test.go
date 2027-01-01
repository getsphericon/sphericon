package external_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalConnectionReadScopesAndRedaction(t *testing.T) {
	env := testhelper.Setup(t)
	path := apilinks.ConnectionsGet(string(entityIDString(fixtures.ConnectionAcmeVonageID))).String()
	get := func(bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		return env.Serve(req)
	}

	forbidden := get(env.ScopedBearer(t, apitokens.ScopeContactsRead))
	assert.Equal(t, http.StatusForbidden, forbidden.Code)
	foreign := get(env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeIntegrationsRead))
	assert.Equal(t, http.StatusNotFound, foreign.Code)

	response := get(env.ScopedBearer(t, apitokens.ScopeIntegrationsRead))
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	assert.Equal(t, "vonage", body["providerId"])
	assert.Equal(t, fixtures.ConnectionAcmeVonageName, body["name"])
	assert.NotContains(t, body, "authorization")
	assert.NotContains(t, response.Body.String(), "fixture-account-acme")
	assert.NotContains(t, response.Body.String(), "fixture-secret-acme")
}

func TestExternalConnectionControlsRespectManagedRestrictions(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeIntegrationsWrite))
	id := entityIDString(fixtures.ConnectionGlobexVonageID)

	_, err := manager.ConnectionsPause(t.Context(), externalapi.ConnectionsPauseParams{ConnectionID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	err = manager.ConnectionsDelete(t.Context(), externalapi.ConnectionsDeleteParams{ConnectionID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// A deleted Connection is gone for its owner: deleting it again is not found, like reading it.
func TestExternalConnectionDeletedAgainIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)

	err := manager.ConnectionsDelete(t.Context(), externalapi.ConnectionsDeleteParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeDeletedID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalConnectionRequiresOAuthToReplaceRevokedAuthorization(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	_, err := manager.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{
		Name:          fixtures.ConnectionAcmeShopifyName,
		Authorization: externalapi.NewOptConnectionSettings(externalapi.ConnectionSettings{"token": "replacement"}),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID), IfMatch: testhelper.ETag(env.ConnectionRevision(t.Context(), t, fixtures.ConnectionAcmeShopifyID))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// An integrator reads every Provider in one response at GET /providers, with no page.
func TestExternalProvidersListAnswersEveryProvider(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	list, err := reader.ProvidersList(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
	for _, entry := range list.Items {
		assert.NotEmpty(t, entry.ProviderID)
		assert.NotEmpty(t, entry.DisplayName)
	}

	other := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	_, err = other.ProvidersList(ctx)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")
}
