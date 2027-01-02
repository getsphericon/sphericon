package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The ordinary app test build has the fixture code in its dependency but the
// Provider only becomes visible after configuring an executor that serves it.
func TestSiteProviderIsNotOfferedBeforeItsInstallation(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.PressOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.PressID)}

	catalog, err := pia.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	ids := providerCatalogIDs(catalog)
	assert.NotContains(t, ids, integrationstest.InstalledEmail().ID)
	assert.NotContains(t, ids, remoteFeedID)
}

func TestSiteRemoteProviderInstallationIsOffered(t *testing.T) {
	env := testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.InstalledEmail().Provider()))
	assertInstalledProviderIsOffered(t, env)
}

func TestSiteRemoteProviderInstallationIsConnected(t *testing.T) {
	env := testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.InstalledEmail().Provider()))
	assertInstalledProviderIsConnected(t, env)
}

func TestSiteRemoteProviderInstallationSendsMail(t *testing.T) {
	env := testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.InstalledEmail().Provider()), testhelper.WorkspaceMailThroughExecutor())
	assertInstalledProviderSends(t, env)
}

func assertInstalledProviderIsOffered(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	pia := env.SiteActor(t, fixtures.PressOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.PressID)}

	catalog, err := pia.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	ids := providerCatalogIDs(catalog)
	assert.Contains(t, ids, integrationstest.InstalledEmail().ID)
}

func assertInstalledProviderIsConnected(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	pia := env.SiteActor(t, fixtures.PressOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.PressID)}
	id := integrationstest.InstalledEmail().ID
	form := fakeIntegrationAccountForm(gofakeit.New(1), id, testhelper.SiteAccess(nil, map[string]string{"key": "another"}),
		firstSenderOf(id, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": "desk@mail.press.test", "byline": "Press Gazette"}))

	// test writes: connecting the installed Provider is the operation under test
	account, err := pia.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, id, account.ProviderID)
	addresses := addressesOn(t, env, testhelper.Key(account.ID))
	assert.Equal(t, []string{"desk@mail.press.test"}, addresses)
}

func assertInstalledProviderSends(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	pia := env.SiteActor(t, fixtures.PressOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.PressID), IntegrationID: eid(fixtures.IntegrationPressInstalledID)}

	// test writes: the send is the operation under test
	sent, err := pia.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, sent.Captured)
	assertPressMessage(t, integrationstest.InstalledEmail().Sends(), fixtures.PressOwnerEmail, "[Test] Sender setup")
}
