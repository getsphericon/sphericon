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

// The list searches by name, ignoring case, keeps one state (Draft until the first publish, then
// Active or Inactive) and orders by the last change, the newest first, or by name, A to Z, each way
// round on request. Alpha stays a draft, Beta is published, Gamma is published and deactivated, in
// that order.
func TestSiteRulesListFiltersByNameAndStateAndSorts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	create := func(name string) siteapi.EntityId {
		t.Helper()
		r, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
			Name:          siteapi.NewOptName(siteapi.Name(name)),
			TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "list_probe"),
			Actions:       []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "probe")},
		}, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
		require.NoError(t, err)
		return r.ID
	}
	publish := func(id siteapi.EntityId) {
		t.Helper()
		_, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, testhelper.Key(id)))},
			siteapi.SiteRulesPublishParams{WorkspaceId: workspaceID, RuleId: id})
		require.NoError(t, err)
	}
	draft := create("List probe Alpha")
	active := create("List probe Beta")
	inactive := create("List probe Gamma")
	publish(active)
	publish(inactive)
	_, err := c.SiteRulesDeactivate(ctx, siteapi.SiteRulesDeactivateParams{WorkspaceId: workspaceID, RuleId: inactive})
	require.NoError(t, err)

	// list reads the page the filter keeps; total is how many Rules it keeps.
	list := func(params siteapi.SiteRulesListParams, total int32) []siteapi.EntityId {
		t.Helper()
		params.WorkspaceId = workspaceID
		params.Search = siteapi.NewOptString("LIST PROBE")
		res, err := c.SiteRulesList(ctx, params)
		require.NoError(t, err)
		assert.Equal(t, total, res.TotalItems, "the total counts what the filter keeps")
		return lo.Map(res.Items, func(r siteapi.SiteRuleResource, _ int) siteapi.EntityId { return r.ID })
	}

	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteRulesListParams{}, 3),
		"the name filter ignores case, and the last changed comes first")
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteRulesListParams{
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityId{draft, active, inactive}, list(siteapi.SiteRulesListParams{
		Sort: siteapi.NewOptSiteRulesSort(siteapi.SiteRulesSortName),
	}, 3), "by name the default is A to Z")
	assert.Equal(t, []siteapi.EntityId{inactive, active, draft}, list(siteapi.SiteRulesListParams{
		Sort:      siteapi.NewOptSiteRulesSort(siteapi.SiteRulesSortName),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionDesc),
	}, 3))

	for state, want := range map[siteapi.SiteRuleState]siteapi.EntityId{
		siteapi.SiteRuleStateDraft:    draft,
		siteapi.SiteRuleStateActive:   active,
		siteapi.SiteRuleStateInactive: inactive,
	} {
		assert.Equal(t, []siteapi.EntityId{want}, list(siteapi.SiteRulesListParams{
			State: []siteapi.SiteRuleState{state},
		}, 1), state)
	}
	assert.Equal(t, []siteapi.EntityId{inactive, draft}, list(siteapi.SiteRulesListParams{
		State: []siteapi.SiteRuleState{siteapi.SiteRuleStateDraft, siteapi.SiteRuleStateInactive},
	}, 2), "several states keep the Rules in any of them")
}

// A row of the list says when its Rule last fired: the newest of its Firings, or null for a Rule that
// never fired. Only the list reads it; the single read answers null.
func TestSiteRulesListSaysWhenEachRuleLastFired(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	fired := testhelper.EID[siteapi.EntityId](fixtures.RuleTagClickedID)

	firings, err := c.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceId: workspaceID, RuleId: fired})
	require.NoError(t, err)
	require.NotEmpty(t, firings.Items)
	newest := time.Time(firings.Items[0].CreatedAt)

	never, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name:          siteapi.NewOptName("Never fired"),
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "never_sent"),
		Actions:       []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "x")},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	res, err := c.SiteRulesList(ctx, siteapi.SiteRulesListParams{WorkspaceId: workspaceID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	byID := lo.SliceToMap(res.Items, func(r siteapi.SiteRuleResource) (siteapi.EntityId, siteapi.SiteRuleResource) { return r.ID, r })

	require.Contains(t, byID, fired)
	at, ok := byID[fired].LastFiredAt.Get()
	require.True(t, ok, "a Rule with Firings has a last fired time")
	assert.WithinDuration(t, newest, time.Time(at), time.Millisecond, "the newest Firing's")

	require.Contains(t, byID, never.ID)
	assert.True(t, byID[never.ID].LastFiredAt.Null, "a Rule that never fired has none")

	got, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceId: workspaceID, RuleId: fired})
	require.NoError(t, err)
	assert.True(t, got.LastFiredAt.Null, "only the list reads it")
}
