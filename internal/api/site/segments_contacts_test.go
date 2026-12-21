package site_test

import (
	"net/http"
	"slices"
	"strconv"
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
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		SegmentID:   testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID),
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	emails := lo.Map(res.Items, func(item siteapi.SiteContactResource, _ int) string {
		return item.Email
	})
	assert.Contains(t, emails, fixtures.ContactLiamEmail)
	assert.NotContains(t, emails, fixtures.ContactNoahEmail, "a contact on another plan is outside the segment")
	assert.EqualValues(t, 1, res.TotalPages, "one page holds them all")
}

// The list pages by number, ascending by Contact id, and its total is the Segment's member count
// (ADR 0342).
func TestSiteSegmentContactsListPagesByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentContactsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		SegmentID:   testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID),
		PageSize:    siteapi.NewOptInt32(100),
	}
	all, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	secondContact, err := lo.Nth(all.Items, 1)
	require.NoError(t, err, "the Segment holds more than one Contact")
	ids := lo.Map(all.Items, func(item siteapi.SiteContactResource, _ int) int64 {
		id, convErr := strconv.ParseInt(string(item.ID), 10, 64)
		require.NoError(t, convErr)
		return id
	})
	assert.True(t, slices.IsSorted(ids), "ascending by id")

	params.PageSize = siteapi.NewOptInt32(1)
	params.Page = siteapi.NewOptInt32(2)
	second, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)

	assert.Equal(t, []siteapi.SiteContactResource{secondContact}, second.Items)
	assert.Equal(t, all.TotalItems, second.TotalItems)
	assert.Equal(t, all.TotalItems, second.TotalPages, "a page of one makes a page of each Contact")

	params.Page = siteapi.NewOptInt32(1000)
	past, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, past.Items, "a page past the last is empty")
	assert.Equal(t, all.TotalItems, past.TotalItems)
}

// The total is the member count of the same Condition.
func TestSiteSegmentContactsListTotalIsTheSegmentsMemberCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	segment := testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID)

	list, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{WorkspaceID: ws, SegmentID: segment, PageSize: siteapi.NewOptInt32(1)})
	require.NoError(t, err)
	erasure, err := c.SiteSegmentErasurePreviewsGet(t.Context(), siteapi.SiteSegmentErasurePreviewsGetParams{WorkspaceID: ws, SegmentID: segment})
	require.NoError(t, err)

	count, ok := erasure.Count.Get()
	require.True(t, ok)
	assert.Equal(t, count, list.TotalItems)
}

// Search is applied to the Segment before its page is cut.
func TestSiteSegmentContactsSearchBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentContactsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID), PageSize: siteapi.NewOptInt32(1), Search: siteapi.NewOptString(fixtures.ContactLiamEmail)}
	res, err := c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	emails := lo.Map(res.Items, func(item siteapi.SiteContactResource, _ int) string { return item.Email })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, emails)
	params.Search = siteapi.NewOptString(fixtures.ContactNoahEmail)
	res, err = c.SiteSegmentContactsList(t.Context(), params)
	require.NoError(t, err)
	require.Empty(t, res.Items)
}

func TestSiteSegmentContactsListUnknownSegmentIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		SegmentID:   testhelper.EID[siteapi.EntityID](999999),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
