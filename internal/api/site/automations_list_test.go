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
// first publish, then Active or Inactive) and orders by the last change, the newest first, or by creation or name, A
// to Z, each way round on request. Duff has one of each state, created and changed Alpha, Beta, Gamma.
func TestSiteAutomationsListFiltersByNameAndStateAndSorts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.DuffID)
	draft := idStr(fixtures.AutomationDuffDraftID)
	active := idStr(fixtures.AutomationDuffActiveID)
	inactive := idStr(fixtures.AutomationDuffInactiveID)

	// list reads the page the filter keeps; total is how many Automations it keeps.
	list := func(params siteapi.SiteAutomationsListParams, total int32) []siteapi.EntityId {
		t.Helper()
		params.WorkspaceId = workspaceID
		params.Search = siteapi.NewOptString("LIST PROBE")
		res, err := c.SiteAutomationsList(ctx, params)
		require.NoError(t, err)
		page := res
		ids := lo.Map(page.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityId { return a.ID })
		assert.Equal(t, total, page.TotalItems, "the total counts what the filter keeps")
		return ids
	}

	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{}, 3),
		"the name filter ignores case, and the last changed comes first")
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt),
	}, 3), "by the last change the default is the newest first")
	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortCreatedAt),
	}, 3), "by creation the default is the newest first")
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortCreatedAt),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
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
			State: []siteapi.SiteAutomationState{state},
		}, 1), state)
	}
}

// Editing an Automation moves it to the top of the default order, the last change first, while the
// creation order stays; a job's write to its Enrollments does not touch the row's update time.
func TestSiteAutomationsListOrdersByTheLastChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.DuffID)
	draft := idStr(fixtures.AutomationDuffDraftID)

	order := func(sort siteapi.SiteAutomationsSort) []siteapi.EntityId {
		t.Helper()
		res, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{
			WorkspaceId: workspaceID,
			Search:      siteapi.NewOptString("LIST PROBE"),
			Sort:        siteapi.NewOptSiteAutomationsSort(sort),
		})
		require.NoError(t, err)
		return lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityId { return a.ID })
	}
	require.Equal(t, draft, order(siteapi.SiteAutomationsSortUpdatedAt)[2], "the oldest change is last")

	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("List probe alpha, edited"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: draft})
	require.NoError(t, err)

	assert.Equal(t, draft, order(siteapi.SiteAutomationsSortUpdatedAt)[0], "the edited one is on top")
	assert.Equal(t, draft, order(siteapi.SiteAutomationsSortCreatedAt)[2], "creation order is unchanged")
}

// The list keeps, on request, the Automations whose live version has an email step in any of its
// paths: the Automations a member may record an opt-out of. Meridian's draft-only Automation has
// its email step in the draft alone, its HTTP and Tags one names "email" only in a body and a Tag,
// its inactive one still has its email step, and its archived one is not listed at all; Vantage's
// split Automation has its email step inside a Split's path.
func TestSiteAutomationsListKeepsThoseThatSendEmail(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sendersOf := func(actor string, workspaceID int64) []siteapi.EntityId {
		t.Helper()
		res, err := env.SiteActor(t, actor).SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), SendsEmail: siteapi.NewOptBool(true), PageSize: siteapi.NewOptInt32(100),
		})
		require.NoError(t, err)
		return lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityId { return a.ID })
	}

	meridian := sendersOf(fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID)
	vantage := sendersOf(fixtures.VantageOwnerVeraEmail, fixtures.VantageID)

	assert.Subset(t, meridian, []siteapi.EntityId{idStr(fixtures.AutomationMeridianWelcomeID), idStr(fixtures.AutomationMeridianInactiveID)})
	for _, left := range []int64{fixtures.AutomationMeridianDraftOnlyID, fixtures.AutomationMeridianNoEmailID, fixtures.AutomationMeridianArchivedID, fixtures.AutomationMeridianEmptyID} {
		assert.NotContains(t, meridian, idStr(left))
	}
	assert.Equal(t, []siteapi.EntityId{idStr(fixtures.AutomationVantageSplitEmailID)}, vantage, "the email step in a Split's path counts, a wait alone does not")
}

// The list counts each row's Enrollments (ADR 0209): the active ones now, those that began in the
// last 7 days and those that ended failed in them. An Automation never published has none, an
// archived one has no failed count, and a kept one's failed count is Needs attention's.
func TestSiteAutomationsListCountsTheEnrollmentsOfEachRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.DuffID)
	countsOf := func(archived bool) map[siteapi.EntityId]siteapi.SiteAutomationResource {
		t.Helper()
		res, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceId: ws, Archived: siteapi.NewOptBool(archived), PageSize: siteapi.NewOptInt32(100)})
		require.NoError(t, err)
		return lo.SliceToMap(res.Items, func(a siteapi.SiteAutomationResource) (siteapi.EntityId, siteapi.SiteAutomationResource) {
			return a.ID, a
		})
	}

	kept := countsOf(false)
	beta := kept[idStr(fixtures.AutomationDuffActiveID)].Counts
	require.False(t, beta.Null)
	assert.Equal(t, siteapi.AutomationEnrollmentCounts{InProgress: 2, Entered: 3, Failed: 2}, beta.Value,
		"two are active, three began inside the week, two ended failed inside it (the one that ended 10 days ago is out)")
	assert.True(t, kept[idStr(fixtures.AutomationDuffDraftID)].Counts.Null, "never published")

	delta := countsOf(true)[idStr(fixtures.AutomationDuffArchivedID)].Counts
	require.False(t, delta.Null)
	assert.Equal(t, siteapi.AutomationEnrollmentCounts{InProgress: 1, Entered: 2, Failed: 0}, delta.Value, "an archived Automation's failed Enrollments are not counted")

	item, ok := testhelper.AttentionItemAbout(attentionOf(t, c, ws), siteapi.AttentionKindEnrollmentsFailed, fixtures.AutomationDuffActiveID)
	require.True(t, ok)
	assert.EqualValues(t, beta.Value.Failed, item.Count, "the failed count is the one Needs attention reports")
}
