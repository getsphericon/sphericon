package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Acme's catalogues are listed for its members; a foreign workspace's workspaceID is a
// 404 (never a leak), and anonymous callers are rejected.
func TestSiteCataloguesListForMembersOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	foreign := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)

	automations, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.NotEmpty(t, automations.Items)
	_, err = c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	templates, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.NotEmpty(t, templates.Items)
	_, err = c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	hooks, err := c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.NotEmpty(t, hooks.Items)
	_, err = c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	fields, err := c.SiteCustomFieldsList(ctx, siteapi.SiteCustomFieldsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.NotEmpty(t, fields.Items)
	_, err = c.SiteCustomFieldsList(ctx, siteapi.SiteCustomFieldsListParams{WorkspaceID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	anon := env.SiteAnonymous(t)
	_, err = anon.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: acme})
	require.Error(t, err)
	_, err = anon.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: acme})
	require.Error(t, err)
	_, err = anon.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: acme})
	require.Error(t, err)
	_, err = anon.SiteCustomFieldsList(ctx, siteapi.SiteCustomFieldsListParams{WorkspaceID: acme})
	require.Error(t, err)
}

// SqLists holds three webhook endpoints.
func TestSiteListsHonorPagination(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	ctx := t.Context()

	page, err := c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqListsID), Page: siteapi.NewOptInt32(1), PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	pageIDs := lo.Map(page.Items, func(e siteapi.SiteWebhookEndpointResource, _ int) int64 { return testhelper.Key(e.ID) })
	assert.Equal(t, []int64{fixtures.WebhookSqListsOneID}, pageIDs, "the first page of one holds the first endpoint")
	assert.EqualValues(t, 1, page.PageSize)
	assert.EqualValues(t, 3, page.TotalItems)
}

func TestSiteContactsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	del := func(workspaceID siteapi.EntityID, id siteapi.EntityID) error {
		return c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceID: workspaceID, ContactID: id})
	}

	require.NoError(t, del(testhelper.EID[siteapi.EntityID](fixtures.AcmeID), idStr(fixtures.ContactBobID)))
	_, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	testhelper.SiteRefusal(t, del(testhelper.EID[siteapi.EntityID](fixtures.AcmeID), idStr(fixtures.ContactBobID)), http.StatusNotFound, "already gone")
	testhelper.SiteRefusal(t, del(testhelper.EID[siteapi.EntityID](fixtures.GlobexID), idStr(fixtures.ContactAliceID)), http.StatusNotFound, "foreign workspace")
}

func TestSiteInvitationsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	id := testhelper.EID[siteapi.EntityID](fixtures.InvitationAcmePendingID)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: id}

	// A plain member may not revoke.
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	err := member.SiteInvitationsDelete(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	err = owner.SiteInvitationsDelete(ctx, params)
	require.NoError(t, err)

	// Revoked: deleting again and a foreign workspace are both 404.
	for _, p := range []siteapi.SiteInvitationsDeleteParams{
		params,
		{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), InvitationID: id},
	} {
		err = owner.SiteInvitationsDelete(ctx, p)
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	}
}
