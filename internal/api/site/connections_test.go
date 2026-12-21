package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteConnectionsAccountSetup(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)

	names := []siteapi.Name{"Production account", "Testing account"}
	createdIDs := make([]siteapi.EntityID, 0, len(names))
	for _, name := range names {
		created, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderID:    "vonage",
			Name:          name,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
			Sender:        smsFirstSender("vonage"),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
		require.NoError(t, err)
		createdIDs = append(createdIDs, created.ID)
		assert.Equal(t, "vonage", created.ProviderID)
		assert.EqualValues(t, 1, created.SettingsVersion)

		read, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: acme, ConnectionID: created.ID})
		require.NoError(t, err)
		assert.Equal(t, name, read.Name)
		assert.False(t, read.Managed)
		assert.True(t, read.CanChangeAuthorization)
		assert.True(t, read.CanSetPause)
		assert.True(t, read.CanDelete)
		encoded, err := json.Marshal(read)
		require.NoError(t, err)
		assert.NotContains(t, string(encoded), "fixture-key")
		assert.NotContains(t, string(encoded), "fixture-secret")

		_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: globex, ConnectionID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = other.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{Name: "Another Workspace"},
			siteapi.SiteConnectionsUpdateParams{WorkspaceID: globex, ConnectionID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	}

	connections, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	for _, id := range createdIDs {
		assert.Contains(t, connectionIDs(connections), id)
	}
	foreign, err := other.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: globex})
	require.NoError(t, err)
	for _, id := range createdIDs {
		assert.NotContains(t, connectionIDs(foreign), id)
	}
	_, err = other.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: acme})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	after, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	accountsOfSenders := lo.Map(after, func(row siteapi.SiteIntegrationResource, _ int) siteapi.EntityID {
		return row.Config.OneOf.SiteGenericConfig.ConnectionID.Or("")
	})
	sendingAccounts := lo.Intersect(accountsOfSenders, createdIDs)
	assert.ElementsMatch(t, createdIDs, sendingAccounts, "each account is saved with its first sender")
}

func connectionIDs(rows []siteapi.ConnectionResource) []siteapi.EntityID {
	ids := make([]siteapi.EntityID, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].ID)
	}
	return ids
}

func TestSiteConnectionRemovalRequiresMovingItsSenders(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSenderFrom("vonage", "Globex"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	sender := senderOfAccount(t.Context(), t, owner, workspace, account.ID)

	dependencyParams := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: workspace, ConnectionID: account.ID}
	remove := siteapi.SiteConnectionsDeleteParams(dependencyParams)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	testhelper.SiteRefusal(t, member.SiteConnectionsDelete(ctx, remove), http.StatusForbidden)

	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx, remove), http.StatusConflict)
	deps, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: sender.ID, Name: siteapi.Name(sender.Name)}}, deps.Senders)

	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerSenders), deps.DeleteBlockedBy)
	_, err = owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams(dependencyParams))
	require.NoError(t, err)
	_, err = owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: sender.ID})
	require.NoError(t, err)
	require.NoError(t, owner.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: workspace, IntegrationID: sender.ID}))
	require.NoError(t, owner.SiteConnectionsDelete(ctx, remove))
	_, err = owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteManagedConnectionEnforcesMemberControls(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	other := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	id := testhelper.EID[siteapi.EntityID](fixtures.ConnectionGlobexVonageID)

	account, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	assert.True(t, account.Managed)
	assert.False(t, account.CanChangeAuthorization)
	assert.False(t, account.CanSetPause)
	assert.False(t, account.CanDelete)

	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Globex"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	deps, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: sender.ID, Name: siteapi.Name(sender.Name)}}, deps.Senders)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerManaged), deps.DeleteBlockedBy)

	update := siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: id}
	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name: account.Name, Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "replacement"}),
	}, update)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx,
		siteapi.SiteConnectionsDeleteParams{WorkspaceID: workspace, ConnectionID: id}), http.StatusForbidden)
	_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: id,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
