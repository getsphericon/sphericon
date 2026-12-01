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

// The list searches the whole collection by name, ignoring case, keeps one state (Draft until the
// first publish, then Active or Inactive) and orders by creation, the newest first, or by name, A
// to Z, each way round on request. Duff has one of each state, created Alpha, Beta, Gamma.
func TestSiteAutomationsListFiltersByNameAndStateAndSorts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ctx := t.Context()
	workspaceID := siteapi.WorkspaceId(fixtures.DuffPublicID)
	draft := idStr(fixtures.AutomationDuffDraftID)
	active := idStr(fixtures.AutomationDuffActiveID)
	inactive := idStr(fixtures.AutomationDuffInactiveID)

	// list reads the page the filter keeps; total is how many Automations it keeps.
	list := func(params siteapi.SiteAutomationsListParams, total int32) []siteapi.EntityId {
		t.Helper()
		params.WorkspaceId = workspaceID
		params.Name = siteapi.NewOptString("LIST PROBE")
		res, err := c.SiteAutomationsList(ctx, params)
		require.NoError(t, err)
		page := res
		ids := lo.Map(page.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityId { return a.ID })
		assert.Equal(t, total, page.TotalItems, "the total counts what the filter keeps")
		return ids
	}

	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{}, 3),
		"the name filter ignores case, and the newest comes first")
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortName),
	}, 3), "by name the default is A to Z")
	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortName),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionDesc),
	}, 3))

	for state, want := range map[siteapi.SiteAutomationState]siteapi.EntityId{
		siteapi.SiteAutomationStateDraft:    draft,
		siteapi.SiteAutomationStateActive:   active,
		siteapi.SiteAutomationStateInactive: inactive,
	} {
		assert.Equal(t, []siteapi.EntityId{want}, list(siteapi.SiteAutomationsListParams{
			State: siteapi.NewOptSiteAutomationState(state),
		}, 1), state)
	}
}
