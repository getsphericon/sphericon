package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The list keeps the Workspace's own Rules without the deleted ones, searches by name, ignoring case, keeps
// the asked states (Draft until the first publish, then Active or Inactive) and orders ascending by id, or by
// the last change or by name on request, each way round. The total counts what the filter keeps.
func TestSiteRulesListFiltersByNameAndStateAndSorts(t *testing.T) {
	const (
		draft, active, edited   = fixtures.RuleBookDraftID, fixtures.RuleBookActiveID, fixtures.RuleBookEditedID
		paused, pausedEdited    = fixtures.RuleBookPausedID, fixtures.RuleBookPausedEditedID
		everything              = fixtures.RuleBookEverythingID
		draftOnly, live, halted = siteapi.SiteRuleStateDraft, siteapi.SiteRuleStateActive, siteapi.SiteRuleStateInactive
	)
	byName, byChange := siteapi.NewOptSiteRulesSort(siteapi.SiteRulesSortName), siteapi.NewOptSiteRulesSort(siteapi.SiteRulesSortUpdatedAt)
	ascending, descending := siteapi.NewOptSortDirection(siteapi.SortDirectionAsc), siteapi.NewOptSortDirection(siteapi.SortDirectionDesc)
	for name, tc := range map[string]struct {
		params siteapi.SiteRulesListParams
		want   []int64
	}{
		"as it is":                         {siteapi.SiteRulesListParams{}, []int64{draft, active, edited, paused, pausedEdited, everything}},
		"by name":                          {siteapi.SiteRulesListParams{Sort: byName}, []int64{pausedEdited, paused, everything, draft, edited, active}},
		"by name, Z to A":                  {siteapi.SiteRulesListParams{Sort: byName, Direction: descending}, []int64{active, edited, draft, everything, paused, pausedEdited}},
		"by the change, newest at the top": {siteapi.SiteRulesListParams{Sort: byChange, Direction: descending}, []int64{draft, active, edited, paused, pausedEdited, everything}},
		"by the change, oldest at the top": {siteapi.SiteRulesListParams{Sort: byChange, Direction: ascending},
			[]int64{everything, pausedEdited, paused, edited, active, draft}},
		"named in another case": {siteapi.SiteRulesListParams{Search: siteapi.NewOptString("TAG THE")}, []int64{active, edited}},
		"never published":       {siteapi.SiteRulesListParams{State: []siteapi.SiteRuleState{draftOnly}}, []int64{draft, everything}},
		"acting":                {siteapi.SiteRulesListParams{State: []siteapi.SiteRuleState{live}}, []int64{active, edited}},
		"stopped":               {siteapi.SiteRulesListParams{State: []siteapi.SiteRuleState{halted}}, []int64{paused, pausedEdited}},
		"in either of two states": {siteapi.SiteRulesListParams{State: []siteapi.SiteRuleState{draftOnly, halted}},
			[]int64{draft, paused, pausedEdited, everything}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := tc.params
			params.WorkspaceID = eid(fixtures.RuleBookID)

			listed, err := rose.SiteRulesList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(listed.Items, func(r siteapi.SiteRuleResource, _ int) int64 { return testhelper.Key(r.ID) })
			assert.Equal(t, tc.want, ids)
		})
	}
}

// A row of the list says when its Rule last fired: the newest of its Firings, or null for a Rule that never
// fired.
func TestSiteRulesListSaysWhenEachRuleLastFired(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesListParams{WorkspaceID: eid(fixtures.RuleBookID)}

	listed, err := rose.SiteRulesList(t.Context(), params)

	require.NoError(t, err)
	fired := lo.Filter(listed.Items, func(r siteapi.SiteRuleResource, _ int) bool { return !r.LastFiredAt.Null })
	ids := lo.Map(fired, func(r siteapi.SiteRuleResource, _ int) siteapi.EntityID { return r.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.RuleBookActiveID)}, ids)
	assert.Equal(t, int32(6), listed.TotalItems, "the deleted Rules are left out")
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), time.Time(fired[0].LastFiredAt.Value), time.Second)
}

// Only the list reads when a Rule last fired; the single read answers null.
func TestSiteRulesGetDoesNotSayWhenTheRuleLastFired(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookActiveID)}

	rule, err := rose.SiteRulesGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, rule.LastFiredAt.Null)
}
