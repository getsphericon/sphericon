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

func TestSiteSegmentContactsListReturnsOnlyMatchingContacts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteSegmentContactsList(ctx, siteapi.SiteSegmentContactsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		SegmentId:   testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID),
		Limit:       siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	emails := lo.Map(res.Items, func(item siteapi.SiteContactResource, _ int) string {
		return item.Email
	})
	assert.Contains(t, emails, fixtures.ContactLiamEmail)
	assert.NotContains(t, emails, fixtures.ContactNoahEmail, "a contact on another plan is outside the segment")
	assert.True(t, res.NextCursor.Null, "one page holds them all")
}

// The list is read by a cursor: a page of one hands out the cursor of the next, which reads on
// from the Contact after it.
func TestSiteSegmentContactsListPagesByCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentContactsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		SegmentId:   testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID),
		Limit:       siteapi.NewOptInt32(100),
	}
	all, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	firstContact, err := lo.Nth(all.Items, 0)
	require.NoError(t, err)
	secondContact, err := lo.Nth(all.Items, 1)
	require.NoError(t, err, "the Segment holds more than one Contact")
	params.Limit = siteapi.NewOptInt32(1)

	first, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	params.Cursor = siteapi.NewOptString(first.NextCursor.Value)
	second, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)

	assert.Equal(t, []siteapi.SiteContactResource{firstContact}, first.Items)
	assert.Equal(t, []siteapi.SiteContactResource{secondContact}, second.Items)
}

// Search is applied to the Segment before its cursor page is cut.
func TestSiteSegmentContactsSearchBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID), Limit: siteapi.NewOptInt32(1), Search: siteapi.NewOptString(fixtures.ContactLiamEmail)}
	res, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	emails := lo.Map(res.Items, func(item siteapi.SiteContactResource, _ int) string { return item.Email })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, emails)
	params.Search = siteapi.NewOptString(fixtures.ContactNoahEmail)
	res, err = c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	require.Empty(t, res.Items)
}

// A cursor no page handed out is refused.
func TestSiteSegmentContactsListRefusesABadCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		SegmentId:   testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID),
		Cursor:      siteapi.NewOptString("not-a-cursor"),
	})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteSegmentContactsListUnknownSegmentIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		SegmentId:   testhelper.EID[siteapi.EntityId](999999),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
