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
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	before, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: acme})
	require.NoError(t, err)

	names := []siteapi.Name{"Production account", "Testing account"}
	createdIDs := make([]siteapi.EntityId, 0, len(names))
	for _, name := range names {
		created, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderId:    "vonage",
			Name:          name,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
			Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Acme"})),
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
	known := lo.SliceToMap(before, func(row siteapi.SiteIntegrationResource) (siteapi.EntityId, bool) { return row.ID, true })
	added := lo.Filter(after, func(row siteapi.SiteIntegrationResource, _ int) bool { return !known[row.ID] })
	assert.Equal(t, []string{"Acme", "Acme"}, lo.Map(added, func(row siteapi.SiteIntegrationResource, _ int) string {
		return row.Config.OneOf.SiteGenericConfig.Values["from"]
	}), "each account is saved with its first sender, and nothing else is written")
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
	// test writes: an account is saved with its first sender, the one whose move the removal waits for.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Globex"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	dependencyParams := siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ID: account.ID}
	remove := siteapi.SiteConnectionsDeleteParams(dependencyParams)
	senders := testhelper.SenderOfAccount(t.Context(), t, owner, workspace, account.ID)
	sender := senders

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = member.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	testhelper.SiteRefusal(t, member.SiteConnectionsDelete(ctx, remove), http.StatusForbidden)

	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx, remove), http.StatusConflict)
	deps, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: sender.ID, Name: siteapi.Name(sender.Name)}}, deps.Senders)

	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerSenders), deps.DeleteBlockedBy)
	_, err = owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams(dependencyParams))
	require.NoError(t, err)
	_, err = owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: sender.ID})
	require.NoError(t, err)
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

	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Globex"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	deps, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionSender{{ID: sender.ID, Name: siteapi.Name(sender.Name)}}, deps.Senders)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerManaged), deps.DeleteBlockedBy)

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
