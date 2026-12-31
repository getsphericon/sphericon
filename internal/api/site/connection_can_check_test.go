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

// canCheckEnv is an Instance with Vonage, which rejects every key (an answer of the check all the same), and
// a Provider that asks nothing of an account, which the fixture's Connection 985010 is of.
func canCheckEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(*http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		response.WriteHeader(http.StatusUnauthorized)
		return response.Result(), nil
	})}, "")))
	accountFree := integrationstest.AccountFeed{AccountFree: true}.Provider()
	accountFree.Manifest.ProviderId = "fixture-reception-rewrap"
	require.NoError(t, registry.Register(accountFree))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
}

// canCheck is true exactly where the check is not refused as unsupported, for every kind of account: the
// two tests below hold the same accounts.
func TestSiteConnectionsGetSaysWhetherAnAccountCanBeChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		actor     string
		workspace int64
		account   int64
		want      bool
	}{
		"authorized by OAuth":                      {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeShopifyID, true},
		"settings the Workspace may change":        {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeVonageID, true},
		"settings the Workspace may not change":    {fixtures.OwnerJaneEmail, fixtures.GlobexID, fixtures.ConnectionGlobexVonageID, true},
		"a Provider that asks nothing of accounts": {fixtures.OwnerJaneEmail, fixtures.GlobexID, 985010, false},
		"a Provider with no manifest":              {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeCallbackPlainID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := canCheckEnv(t)
			owner := env.SiteActor(t, tc.actor)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(tc.workspace), ConnectionID: eid(tc.account)}

			account, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, account.CanCheck)
		})
	}
}

func TestSiteConnectionsCheckAnswersWhereAnAccountCanBeChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		actor     string
		workspace int64
		account   int64
	}{
		"authorized by OAuth":                   {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeShopifyID},
		"settings the Workspace may change":     {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeVonageID},
		"settings the Workspace may not change": {fixtures.OwnerJaneEmail, fixtures.GlobexID, fixtures.ConnectionGlobexVonageID},
	} {
		t.Run(name, func(t *testing.T) {
			env := canCheckEnv(t)
			owner := env.SiteActor(t, tc.actor)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(tc.workspace), ConnectionID: eid(tc.account)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateUnavailable, report.Access)
		})
	}
}

func TestSiteConnectionsCheckRefusesWhereAnAccountCannotBeChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		actor     string
		workspace int64
		account   int64
	}{
		"a Provider that asks nothing of accounts": {fixtures.OwnerJaneEmail, fixtures.GlobexID, 985010},
		"a Provider with no manifest":              {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeCallbackPlainID},
	} {
		t.Run(name, func(t *testing.T) {
			env := canCheckEnv(t)
			owner := env.SiteActor(t, tc.actor)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(tc.workspace), ConnectionID: eid(tc.account)}

			_, err := owner.SiteConnectionsCheck(t.Context(), params)

			message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
			assert.Equal(t, i18n.T(i18n.ErrorsProviderSetupUnsupported, nil), message)
		})
	}
}
