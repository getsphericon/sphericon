package external_test

import (
	"context"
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

// readConnection reads the Vonage account of Acme over plain HTTP with the bearer.
func readConnection(t *testing.T, env *testhelper.TestEnv, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	path := apilinks.ConnectionsGet(string(entityIDString(fixtures.ConnectionAcmeVonageID))).String()
	return send(t, env, bearer, http.MethodGet, path, "", nil)
}

func TestExternalConnectionIsReadWithoutItsAuthorization(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeIntegrationsRead)

	response := readConnection(t, env, bearer)

	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	body := bodyOf(t, response)
	assert.Equal(t, "vonage", body["providerId"])
	assert.Equal(t, fixtures.ConnectionAcmeVonageName, body["name"])
	assert.NotContains(t, body, "authorization")
	assert.NotContains(t, response.Body.String(), "fixture-account-acme")
	assert.NotContains(t, response.Body.String(), "fixture-secret-acme")
}

func TestExternalConnectionReadIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		workspaceID int64
		scope       apitokens.Scope
		status      int
	}{
		"without integrations:read": {fixtures.AcmeID, apitokens.ScopeContactsRead, http.StatusForbidden},
		"from another Workspace":    {fixtures.GlobexID, apitokens.ScopeIntegrationsRead, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			bearer := env.ScopedBearerFor(t, tc.workspaceID, tc.scope)

			response := readConnection(t, env, bearer)

			assert.Equal(t, tc.status, response.Code, response.Body.String())
		})
	}
}

func TestExternalConnectionControlsRespectManagedRestrictions(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeIntegrationsWrite))
	id := entityIDString(fixtures.ConnectionGlobexVonageID)
	for name, control := range map[string]func(context.Context) error{
		"a pause": func(ctx context.Context) error {
			_, err := manager.ConnectionsPause(ctx, externalapi.ConnectionsPauseParams{ConnectionID: id})
			return err
		},
		"a delete": func(ctx context.Context) error {
			return manager.ConnectionsDelete(ctx, externalapi.ConnectionsDeleteParams{ConnectionID: id})
		},
	} {
		t.Run(name, func(t *testing.T) {
			before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionGlobexVonageID)

			err := control(t.Context())

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionGlobexVonageID)
			assert.Equal(t, before.Paused, after.Paused)
			assert.Equal(t, before.DiscardedAt, after.DiscardedAt)
		})
	}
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
	before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeShopifyID)

	_, err := manager.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{
		Name:          fixtures.ConnectionAcmeShopifyName,
		Authorization: externalapi.NewOptConnectionAuthorizationInput(testhelper.ExternalAccess(nil, map[string]string{"token": "replacement"})),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID), IfMatch: testhelper.ETag(env.ConnectionRevision(t.Context(), t, fixtures.ConnectionAcmeShopifyID))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeShopifyID)
	assert.Equal(t, before.AuthorizationEncrypted, stored.AuthorizationEncrypted)
}

// An integrator reads every Provider in one response at GET /providers, with no page.
func TestExternalProvidersListAnswersEveryProvider(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	list, err := reader.ProvidersList(t.Context())

	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
	for _, entry := range list.Items {
		assert.NotEmpty(t, entry.ProviderID)
		assert.NotEmpty(t, entry.DisplayName)
	}
}

func TestExternalProvidersListNeedsTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)

	_, err := writer.ProvidersList(t.Context())

	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")
}
