package site_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// canCheck is true exactly where the check is not refused as unsupported, for every kind of account.
func TestSiteConnectionCanCheckWhereTheCheckIsNotRefused(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(*http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		response.WriteHeader(http.StatusUnauthorized)
		return response.Result(), nil
	})}, "")))
	// The fixture's Connection 985010 is of a Provider that asks nothing of an account.
	accountFree := integrationstest.AccountFeed{AccountFree: true}.Provider()
	accountFree.Manifest.ProviderId = "fixture-reception-rewrap"
	require.NoError(t, registry.Register(accountFree))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	unsupported := i18n.T(i18n.ErrorsProviderSetupUnsupported, nil)

	for _, tt := range []struct {
		name      string
		actor     *siteapi.Client
		workspace siteapi.EntityID
		id        siteapi.EntityID
		canCheck  bool
		refusal   string
	}{
		{"authorized by OAuth", john, acme, testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeShopifyID), true, ""},
		{"settings the Workspace may change", john, acme, testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID), true, ""},
		{"settings the Workspace may not change", jane, globex, testhelper.EID[siteapi.EntityID](fixtures.ConnectionGlobexVonageID), true, ""},
		{"a Provider that asks nothing of an account", jane, globex, testhelper.EID[siteapi.EntityID](985010), false, unsupported},
		{"a Provider with no manifest", john, acme, testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeCallbackPlainID), false, unsupported},
	} {
		t.Run(tt.name, func(t *testing.T) {
			read, err := tt.actor.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: tt.workspace, ConnectionID: tt.id})
			require.NoError(t, err)
			assert.Equal(t, tt.canCheck, read.CanCheck)

			// test writes: a check that finds a fault records it.
			_, err = tt.actor.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: tt.workspace, ConnectionID: tt.id})
			refusal := refusalMessage(t, err)
			assert.Equal(t, tt.refusal, refusal)
		})
	}
}

// refusalMessage is what a request was refused with, "" for one that was answered.
func refusalMessage(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	return testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
}
