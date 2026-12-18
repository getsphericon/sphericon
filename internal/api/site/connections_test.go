package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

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
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	before, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: acme})
	require.NoError(t, err)

	names := []siteapi.Name{"Production account", "Testing account"}
	createdIDs := make([]siteapi.EntityId, 0, len(names))
	for _, name := range names {
		created, err := owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
			ProviderId:    "vonage",
			Name:          name,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
		require.NoError(t, err)
		createdIDs = append(createdIDs, created.ID)
		assert.Equal(t, "vonage", created.ProviderId)
		assert.EqualValues(t, 1, created.SettingsVersion)

		read, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: acme, ID: created.ID})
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

		_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: globex, ID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = other.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{Name: "Another Workspace"},
			siteapi.SiteConnectionsUpdateParams{WorkspaceId: globex, ID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	}

	connections, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: acme})
	require.NoError(t, err)
	for _, id := range createdIDs {
		assert.Contains(t, connectionIDs(connections), id)
	}
	foreign, err := other.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: globex})
	require.NoError(t, err)
	for _, id := range createdIDs {
		assert.NotContains(t, connectionIDs(foreign), id)
	}
	_, err = other.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: acme})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	after, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: acme})
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func connectionIDs(rows []siteapi.ConnectionResource) []siteapi.EntityId {
	ids := make([]siteapi.EntityId, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func TestSiteConnectionRemovalRequiresMovingItsSenders(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteCreateIntegrationConfigInputSum(
			siteapi.ConnectedSmsConfigInput{ConnectionId: account.ID, Settings: siteapi.SmsSenderSettings{"from": "Globex"}},
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	deps, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: sender.ID, Name: siteapi.Name(sender.Name)}}, deps.Senders)

	remove := siteapi.SiteConnectionsDeleteParams{WorkspaceId: workspace, ID: account.ID}
	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx, remove), http.StatusConflict)
	require.NoError(t, owner.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceId: workspace, ID: sender.ID}))
	require.NoError(t, owner.SiteConnectionsDelete(ctx, remove))
	_, err = owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ID: account.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteManagedConnectionEnforcesMemberControls(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	other := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	id := testhelper.EID[siteapi.EntityId](fixtures.ConnectionGlobexVonageID)

	account, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	assert.True(t, account.Managed)
	assert.False(t, account.CanChangeAuthorization)
	assert.False(t, account.CanSetPause)
	assert.False(t, account.CanDelete)

	update := siteapi.SiteConnectionsUpdateParams{WorkspaceId: workspace, ID: id}
	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{
		Name: account.Name, Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "replacement"}),
	}, update)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = owner.SiteConnectionsSetPause(ctx, &siteapi.SetConnectionPauseInput{Paused: true},
		siteapi.SiteConnectionsSetPauseParams{WorkspaceId: workspace, ID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx,
		siteapi.SiteConnectionsDeleteParams{WorkspaceId: workspace, ID: id}), http.StatusForbidden)
	_, err = other.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
