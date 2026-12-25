package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The list orders ascending by id, or by name or by the last change on request, each way round.
// Bravo is made first and changed last.
func TestSiteSegmentsListSorts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	create := func(name string) siteapi.EntityID {
		t.Helper()
		seg, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
			Name:      siteapi.Name(name),
			Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
		}, siteapi.SiteSegmentsCreateParams{WorkspaceID: workspaceID})
		require.NoError(t, err)
		return seg.ID
	}
	bravo := create("Sort probe Bravo")
	alpha := create("Sort probe Alpha")
	charlie := create("Sort probe Charlie")
	_, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Sort probe Bravo 2")},
		siteapi.SiteSegmentsUpdateParams{WorkspaceID: workspaceID, SegmentID: bravo})
	require.NoError(t, err)

	list := func(params siteapi.SiteSegmentsListParams) []siteapi.EntityID {
		t.Helper()
		params.WorkspaceID = workspaceID
		params.Search = siteapi.NewOptString("sort probe")
		res, err := c.SiteSegmentsList(ctx, params)
		require.NoError(t, err)
		return lo.Map(res.Items, func(s siteapi.SiteSegmentListItem, _ int) siteapi.EntityID { return s.ID })
	}
	byName := siteapi.NewOptSiteSegmentsSort(siteapi.SiteSegmentsSortName)
	byUpdate := siteapi.NewOptSiteSegmentsSort(siteapi.SiteSegmentsSortUpdatedAt)
	asc, desc := siteapi.NewOptSortDirection(siteapi.SortDirectionAsc), siteapi.NewOptSortDirection(siteapi.SortDirectionDesc)

	assert.Equal(t, []siteapi.EntityID{bravo, alpha, charlie}, list(siteapi.SiteSegmentsListParams{}), "the catalogue is ascending by id")
	assert.Equal(t, []siteapi.EntityID{alpha, bravo, charlie}, list(siteapi.SiteSegmentsListParams{Sort: byName}), "by name the default is A to Z")
	assert.Equal(t, []siteapi.EntityID{charlie, bravo, alpha}, list(siteapi.SiteSegmentsListParams{Sort: byName, Direction: desc}))
	assert.Equal(t, []siteapi.EntityID{bravo, charlie, alpha}, list(siteapi.SiteSegmentsListParams{Sort: byUpdate}), "by a time the default is the newest first")
	assert.Equal(t, []siteapi.EntityID{alpha, charlie, bravo}, list(siteapi.SiteSegmentsListParams{Sort: byUpdate, Direction: asc}))
}
