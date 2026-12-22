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

	// Revoked: deleting again is a 404.
	err = owner.SiteInvitationsDelete(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
