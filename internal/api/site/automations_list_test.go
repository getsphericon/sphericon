package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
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
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.DuffID)
	draft := idStr(fixtures.AutomationDuffDraftID)
	active := idStr(fixtures.AutomationDuffActiveID)
	inactive := idStr(fixtures.AutomationDuffInactiveID)

	// list reads the page the filter keeps; total is how many Automations it keeps.
	list := func(params siteapi.SiteAutomationsListParams, total int32) []siteapi.EntityID {
		t.Helper()
		params.WorkspaceID = workspaceID
		params.Search = siteapi.NewOptString("LIST PROBE")
		res, err := c.SiteAutomationsList(ctx, params)
		require.NoError(t, err)
		page := res
		ids := lo.Map(page.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityID { return a.ID })
		assert.Equal(t, total, page.TotalItems, "the total counts what the filter keeps")
		return ids
	}

	assert.Equal(t, []siteapi.EntityID{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{}, 3),
		"the name filter ignores case, and the catalogue is ascending by id")
	assert.Equal(t, []siteapi.EntityID{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityID{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt),
	}, 3), "by the last change the default is the newest first")
	assert.Equal(t, []siteapi.EntityID{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortCreatedAt),
	}, 3), "by creation the default is the newest first")
	assert.Equal(t, []siteapi.EntityID{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortCreatedAt),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityID{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc),
	}, 3))
	assert.Equal(t, []siteapi.EntityID{draft, active, inactive}, list(siteapi.SiteAutomationsListParams{
		Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortName),
	}, 3), "by name the default is A to Z")
	assert.Equal(t, []siteapi.EntityID{inactive, active, draft}, list(siteapi.SiteAutomationsListParams{
		Sort:      siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortName),
		Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionDesc),
	}, 3))

	for state, want := range map[siteapi.SiteAutomationState]siteapi.EntityID{
		siteapi.SiteAutomationStateDraft:    draft,
		siteapi.SiteAutomationStateActive:   active,
		siteapi.SiteAutomationStateInactive: inactive,
	} {
		assert.Equal(t, []siteapi.EntityID{want}, list(siteapi.SiteAutomationsListParams{
			State: []siteapi.SiteAutomationState{state},
		}, 1), state)
	}
}

// Editing an Automation moves it to the top of the default order, the last change first, while the
// creation order stays; a job's write (an Enrollment made through the Rule path) does not move any
// row, as it is written to a table of its own and not to the Automation.
func TestSiteAutomationsListOrdersByTheLastChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.DuffID)
	draft := idStr(fixtures.AutomationDuffDraftID)

	order := func(sort siteapi.SiteAutomationsSort) []siteapi.EntityID {
		t.Helper()
		res, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{
			WorkspaceID: workspaceID,
			Search:      siteapi.NewOptString("LIST PROBE"),
			Sort:        siteapi.NewOptSiteAutomationsSort(sort),
		})
		require.NoError(t, err)
		return lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityID { return a.ID })
	}
	before := order(siteapi.SiteAutomationsSortUpdatedAt)
	require.Equal(t, draft, before[2], "the oldest change is last")

	// test writes: EnrollOnRule is the job's write under test: it makes an Enrollment of Beta, the
	// live Automation, for a Contact it has none for
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(ctx, env.DB.Scoped(fixtures.DuffID),
		automations.EnrollOnRuleInput{AutomationID: fixtures.AutomationDuffActiveID, ContactID: fixtures.ContactDuffPlainGbID})
	require.NoError(t, err)
	require.True(t, made.Enrolled)
	assert.Equal(t, before, order(siteapi.SiteAutomationsSortUpdatedAt), "an Enrollment does not move its Automation")

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("List probe alpha, edited"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: draft})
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
	sendersOf := func(actor string, workspaceID int64) []siteapi.EntityID {
		t.Helper()
		res, err := env.SiteActor(t, actor).SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), SendsEmail: siteapi.NewOptBool(true), PageSize: siteapi.NewOptInt32(100),
		})
		require.NoError(t, err)
		return lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityID { return a.ID })
	}

	meridian := sendersOf(fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID)
	vantage := sendersOf(fixtures.VantageOwnerVeraEmail, fixtures.VantageID)

	assert.Subset(t, meridian, []siteapi.EntityID{idStr(fixtures.AutomationMeridianWelcomeID), idStr(fixtures.AutomationMeridianInactiveID)})
	for _, left := range []int64{fixtures.AutomationMeridianDraftOnlyID, fixtures.AutomationMeridianNoEmailID, fixtures.AutomationMeridianArchivedID, fixtures.AutomationMeridianEmptyID} {
		assert.NotContains(t, meridian, idStr(left))
	}
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.AutomationVantageSplitEmailID)}, vantage, "the email step in a Split's path counts, a wait alone does not")
}

// The list counts each row's Enrollments (ADR 0209): the active ones now, those that began in the
// last 7 days and those that ended failed in them. An Automation never published has none, an
// archived one has no failed count, and a kept one's failed count is Needs attention's.
func TestSiteAutomationsListCountsTheEnrollmentsOfEachRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.DuffID)
	countsOf := func(archived bool) map[siteapi.EntityID]siteapi.SiteAutomationResource {
		t.Helper()
		res, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: ws, Archived: siteapi.NewOptBool(archived), PageSize: siteapi.NewOptInt32(100)})
		require.NoError(t, err)
		return lo.SliceToMap(res.Items, func(a siteapi.SiteAutomationResource) (siteapi.EntityID, siteapi.SiteAutomationResource) {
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
	assert.Equal(t, beta.Value.Failed, item.Count, "the failed count is the one Needs attention reports")
}

// An active Automation whose send would be held shows its hold reason on the list (ADR 0209): the
// same fact, and the same reason, Needs attention lists as blocked. An inactive, archived or never
// published one has none, and neither has an active one that sends or has no email step.
func TestSiteAutomationsListGivesTheHoldReasonOfAnActiveAutomationThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.MeridianID)
	holdOf := func(archived bool) map[siteapi.EntityID]siteapi.NilHoldReason {
		t.Helper()
		res, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: ws, Archived: siteapi.NewOptBool(archived), PageSize: siteapi.NewOptInt32(100)})
		require.NoError(t, err)
		return lo.SliceToMap(res.Items, func(a siteapi.SiteAutomationResource) (siteapi.EntityID, siteapi.NilHoldReason) {
			return a.ID, a.HoldReason
		})
	}

	kept := holdOf(false)
	stopped := kept[idStr(fixtures.AutomationMeridianStoppedID)]
	require.False(t, stopped.Null)
	assert.Equal(t, siteapi.HoldReasonProviderStopped, stopped.Value)
	assert.True(t, kept[idStr(fixtures.AutomationMeridianInactiveID)].Null, "a paused Automation sends nothing")
	assert.True(t, kept[idStr(fixtures.AutomationMeridianNoEmailID)].Null, "no step sends")
	assert.True(t, kept[idStr(fixtures.AutomationMeridianDraftOnlyID)].Null, "its live version does not send through the stopped Integration")
	assert.True(t, holdOf(true)[idStr(fixtures.AutomationMeridianArchivedID)].Null, "an archived Automation sends nothing")

	items := attentionOf(t, c, ws)
	attention := lo.FilterMap(items, func(i siteapi.SiteAttentionItem, _ int) (siteapi.EntityID, bool) {
		return testhelper.AttentionSubjectOf(i.Subject.Value).ID, i.Kind == siteapi.AttentionKindAutomationCannotSend
	})
	listed := lo.Filter(lo.Keys(kept), func(id siteapi.EntityID, _ int) bool { return !kept[id].Null })
	assert.ElementsMatch(t, attention, listed, "the rows with a hold reason are the Automations Needs attention lists")
	item, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindAutomationCannotSend, fixtures.AutomationMeridianStoppedID)
	require.True(t, ok)
	assert.Equal(t, stopped, item.HoldReason, "with the reason Needs attention gives")
}

// Filtering by Active still lists an Automation that cannot send: it has no state of its own.
func TestSiteAutomationsListFilteredByActiveKeepsAnAutomationThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	res, err := c.SiteAutomationsList(t.Context(), siteapi.SiteAutomationsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.MeridianID),
		State:       []siteapi.SiteAutomationState{siteapi.SiteAutomationStateActive},
	})
	require.NoError(t, err)

	assert.Contains(t, lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityID { return a.ID }), idStr(fixtures.AutomationMeridianStoppedID))
}

// An Automation never published has no live version to hold a send, so its row has no hold reason.
func TestSiteAutomationsListGivesNoHoldReasonToAnAutomationNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)

	res, err := c.SiteAutomationsList(t.Context(), siteapi.SiteAutomationsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DuffID), Search: siteapi.NewOptString("LIST PROBE"),
		State: []siteapi.SiteAutomationState{siteapi.SiteAutomationStateDraft},
	})
	require.NoError(t, err)

	holds := lo.SliceToMap(res.Items, func(a siteapi.SiteAutomationResource) (siteapi.EntityID, bool) { return a.ID, a.HoldReason.Null })
	assert.Equal(t, map[siteapi.EntityID]bool{idStr(fixtures.AutomationDuffDraftID): true}, holds)
}
