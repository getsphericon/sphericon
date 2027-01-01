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
// The Bravo of SegStates was made first and changed last.
func TestSiteSegmentsListSorts(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	byName := siteapi.NewOptSiteSegmentsSort(siteapi.SiteSegmentsSortName)
	byUpdate := siteapi.NewOptSiteSegmentsSort(siteapi.SiteSegmentsSortUpdatedAt)

	for name, tc := range map[string]struct {
		sort      siteapi.OptSiteSegmentsSort
		direction siteapi.OptSortDirection
		names     []string
	}{
		"by id by default":                     {names: []string{"Sort probe Bravo", "Sort probe Alpha", "Sort probe Charlie"}},
		"by name, A to Z by default":           {sort: byName, names: []string{"Sort probe Alpha", "Sort probe Bravo", "Sort probe Charlie"}},
		"by name, Z to A":                      {sort: byName, direction: siteapi.NewOptSortDirection(siteapi.SortDirectionDesc), names: []string{"Sort probe Charlie", "Sort probe Bravo", "Sort probe Alpha"}},
		"by last change, the newest first":     {sort: byUpdate, names: []string{"Sort probe Bravo", "Sort probe Charlie", "Sort probe Alpha"}},
		"by last change, the oldest one first": {sort: byUpdate, direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc), names: []string{"Sort probe Alpha", "Sort probe Charlie", "Sort probe Bravo"}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSegmentsListParams{
				WorkspaceID: eid(fixtures.SegStatesID), Search: siteapi.NewOptString("sort probe"), Sort: tc.sort, Direction: tc.direction,
			}

			page, err := sam.SiteSegmentsList(t.Context(), params)

			require.NoError(t, err)
			names := lo.Map(page.Items, func(s siteapi.SiteSegmentListItem, _ int) string { return s.Name })
			assert.Equal(t, tc.names, names)
		})
	}
}
