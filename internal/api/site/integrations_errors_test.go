package site_test

import (
	"cmp"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteIntegrationsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityID](fixtures.AcmeID), testhelper.EID[siteapi.EntityID](fixtures.GlobexID)

	id := testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeGenericAID)
	acmeIDs, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Order(ent.Asc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)

	t.Run("list is scoped and requires a workspace", func(t *testing.T) {
		list, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: acme})
		require.NoError(t, err)
		listedIDs := integrationIDs(list)
		require.Equal(t, acmeIDs, listedIDs, "the Workspace's integrations")
		assert.True(t, slices.IsSortedFunc(list, func(a, b siteapi.SiteIntegrationResource) int {
			return cmp.Compare(testhelper.Key(a.ID), testhelper.Key(b.ID))
		}), "ordered by id")

		_, err = c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: foreign})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)

		_, err = env.SiteAnonymous(t).SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: acme})
		require.Error(t, err)
	})

	t.Run("create validates", func(t *testing.T) {
		_, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("x"), Config: smtpSenderInput(testhelper.EID[siteapi.EntityID](999999), "sender@example.com")},
			siteapi.SiteIntegrationsCreateParams{WorkspaceID: foreign})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("bad"), Config: smtpSenderInput(testhelper.EID[siteapi.EntityID](999999), "sender@example.com")},
			siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme})
		testhelper.SiteRefusal(t, err, http.StatusNotFound, "a relay without a Connection cannot be created")
		storedIDs, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Order(ent.Asc(integration.FieldID)).IDs(ctx)
		require.NoError(t, err)
		assert.Equal(t, acmeIDs, storedIDs, "rejected creates persisted nothing")
	})

	t.Run("get", func(t *testing.T) {
		_, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: foreign, IntegrationID: id})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: acme, IntegrationID: idStr(99999)})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})

	t.Run("update", func(t *testing.T) {
		in := &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")}
		_, err := c.SiteIntegrationsUpdate(ctx, in, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: foreign, IntegrationID: id})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteIntegrationsUpdate(ctx, in, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: acme, IntegrationID: idStr(99999)})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName(" ")},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceID: acme, IntegrationID: id})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		_, err = c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{Config: saveSMTPSettings(idStr(99999), "sender@example.com")},
			siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: acme, IntegrationID: id})
		testhelper.SiteRefusal(t, err, http.StatusNotFound, "a sender cannot select an unknown Connection")

		stored, err := env.Unscoped.Integration.Get(ctx, testhelper.Key(id))
		require.NoError(t, err)
		assert.Equal(t, fixtures.IntegrationAcmeGenericAName, stored.Name, "rejected updates changed nothing")

		// Enabled toggles and demoting a non-default keep working.
		r6, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
			Enabled: siteapi.NewOptBool(false), IsDefault: siteapi.NewOptBool(false),
		}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: acme, IntegrationID: id})
		require.NoError(t, err)
		assert.False(t, r6.Enabled)
	})

	t.Run("archive", func(t *testing.T) {
		err := c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: foreign, IntegrationID: id})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		err = c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: acme, IntegrationID: idStr(99999)})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)

		err = c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: acme, IntegrationID: id})
		require.NoError(t, err)
		archived, err := env.Unscoped.Integration.Query().Where(integration.ID(testhelper.Key(id)), integration.DiscardedAtNotNil()).Exist(ctx)
		require.NoError(t, err)
		assert.True(t, archived, "archived, not removed")
	})
}

func TestSiteSenderSettingsRespectCurrentPermission(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	workspaceID := idStr(fixtures.AcmeID)
	senderID := idStr(fixtures.IntegrationAcmeGenericAID)
	params := siteapi.SiteIntegrationsGetParams{WorkspaceID: workspaceID, IntegrationID: senderID}

	sender, err := admin.SiteIntegrationsGet(ctx, params)
	require.NoError(t, err)
	require.True(t, sender.EditableSettings.IsSet())

	_, err = owner.SiteMembershipsUpdate(ctx,
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: workspaceID, MembershipID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)

	sender, err = admin.SiteIntegrationsGet(ctx, params)
	require.NoError(t, err)
	assert.False(t, sender.EditableSettings.IsSet())
	_, err = admin.SiteIntegrationsSaveCredentials(ctx,
		&siteapi.SiteSaveIntegrationCredentialsInput{Config: saveSMTPSettings(idStr(99999), "sender@example.com")},
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: workspaceID, IntegrationID: senderID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
