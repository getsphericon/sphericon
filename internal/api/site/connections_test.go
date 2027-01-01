package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func connectionIDs(rows []siteapi.ConnectionResource) []siteapi.EntityID {
	return lo.Map(rows, func(row siteapi.ConnectionResource, _ int) siteapi.EntityID { return row.ID })
}

// Acme already has a Vonage account: a Workspace may connect several accounts of one Provider.
func TestSiteConnectionsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewConnectionForm(gofakeit.New(1))

	created, err := john.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, created.Name)
	assert.Equal(t, "vonage", created.ProviderID)
	assert.Equal(t, int32(1), created.SettingsVersion)
	assert.False(t, created.Managed)
	assert.True(t, created.CanChangeAuthorization)
	assert.True(t, created.CanSetPause)
	assert.True(t, created.CanDelete)
	assert.True(t, created.CanCheck)
	encoded, err := json.Marshal(created)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "fixture-key")
	assert.NotContains(t, string(encoded), "fixture-secret")
	stored := storedAccountOf(t, env, testhelper.Key(created.ID))
	assert.Equal(t, storedAccount{string(form.Name), "vonage", map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}}, stored)
}

func TestSiteConnectionsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	account, err := john.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.ConnectionAcmeVonageName), account.Name)
	assert.False(t, account.Managed)
	assert.True(t, account.CanChangeAuthorization)
	assert.True(t, account.CanSetPause)
	assert.True(t, account.CanDelete)
	assert.True(t, account.CanCheck)
	encoded, err := json.Marshal(account)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "fixture-account-acme")
	assert.NotContains(t, string(encoded), "fixture-secret-acme")
}

func TestSiteConnectionsGetRefusesAnotherWorkspacesAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	_, err := jane.SiteConnectionsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteConnectionsUpdateRefusesAnotherWorkspacesAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
	form := fakeConnectionForm(gofakeit.New(1))

	_, err := jane.SiteConnectionsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	kept := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
	assert.Equal(t, fixtures.ConnectionAcmeVonageName, kept.Name)
}

func TestSiteConnectionsList(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.DealerID)}

	accounts, err := owner.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, []siteapi.EntityID{
		eid(fixtures.ConnectionDealerID), eid(fixtures.ConnectionDealerCountingID), eid(fixtures.ConnectionDealerCountingTooID),
		eid(fixtures.ConnectionDealerSubscribedID), eid(fixtures.ConnectionDealerTokenID),
	}, connectionIDs(accounts), "the live accounts of this Workspace, and not the deleted one")
}

func TestSiteConnectionsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeCallbackPlainID)}

	err := john.SiteConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeCallbackPlainID)
	assert.NotNil(t, stored.DiscardedAt)
}

// An account is deleted once the senders on it are: a deleted sender does not hold it.
func TestSiteConnectionsDeleteTakesAnAccountWhoseSenderIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborRetiredID)}

	err := owner.SiteConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionHarborRetiredID)
	assert.NotNil(t, stored.DiscardedAt)
}

func TestSiteConnectionsDeleteRefusesAnAccountWithSenders(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeDefaultRelayID)}

	err := john.SiteConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteConnectionsDeleteRefusesAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeCallbackPlainID)}

	err := mary.SiteConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteConnectionsDependencies(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeDefaultRelayID)}

	uses, err := john.SiteConnectionsDependencies(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: eid(fixtures.IntegrationAcmeDefaultID), Name: fixtures.IntegrationAcmeDefaultName}}, uses.Senders)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerSenders), uses.DeleteBlockedBy)
}

func TestSiteConnectionsDependenciesRefusesAnotherWorkspacesAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	_, err := jane.SiteConnectionsDependencies(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A managed account is read, checked and sent through, and its authorization, pause and deletion are not
// the Workspace's.
func TestSiteConnectionsGetShowsAManagedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionGlobexVonageID)}

	account, err := jane.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, account.Managed)
	assert.False(t, account.CanChangeAuthorization)
	assert.False(t, account.CanSetPause)
	assert.False(t, account.CanDelete)
	assert.True(t, account.CanCheck)
}

func TestSiteManagedConnectionTakesASender(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := fakeNewSenderForm(gofakeit.New(1), smsSender("vonage", eid(fixtures.ConnectionGlobexVonageID), siteapi.SiteSenderValues{"from": "Globex"}))

	sender, err := jane.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptEntityID(eid(fixtures.ConnectionGlobexVonageID)), sender.Config.OneOf.SiteGenericConfig.ConnectionID)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(sender.ID))
	assert.Equal(t, new(int64(fixtures.ConnectionGlobexVonageID)), stored.ConnectionID)
}

func TestSiteConnectionsDependenciesOfAManagedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborManagedID)}

	uses, err := owner.SiteConnectionsDependencies(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{
		{ID: eid(fixtures.IntegrationHarborManagedTextsID), Name: fixtures.IntegrationHarborManagedTextsName},
	}, uses.Senders)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerManaged), uses.DeleteBlockedBy)
}

func TestSiteConnectionsUpdateRefusesTheAuthorizationOfAManagedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionGlobexVonageID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiSecret": "replacement"}))

	_, err := jane.SiteConnectionsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteConnectionsPauseRefusesAManagedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionGlobexVonageID)}

	_, err := jane.SiteConnectionsPause(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteConnectionsDeleteRefusesAManagedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionGlobexVonageID)}

	err := jane.SiteConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
