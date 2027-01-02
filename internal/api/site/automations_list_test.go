package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The list orders by the last change or the creation, the newest first, or by name, A to Z, each way
// round on request, and by id when no sort is asked. Duff's Automations were created and changed in
// the order Alpha (the draft), Beta (the active one), Gamma (the inactive one).
func TestSiteAutomationsListSorts(t *testing.T) {
	forward := []siteapi.EntityID{eid(fixtures.AutomationDuffDraftID), eid(fixtures.AutomationDuffActiveID), eid(fixtures.AutomationDuffInactiveID)}
	backward := []siteapi.EntityID{eid(fixtures.AutomationDuffInactiveID), eid(fixtures.AutomationDuffActiveID), eid(fixtures.AutomationDuffDraftID)}
	ascending, descending := siteapi.NewOptSortDirection(siteapi.SortDirectionAsc), siteapi.NewOptSortDirection(siteapi.SortDirectionDesc)
	byChange := siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt)
	byCreation := siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortCreatedAt)
	byName := siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortName)
	for name, tc := range map[string]struct {
		sort      siteapi.OptSiteAutomationsSort
		direction siteapi.OptSortDirection
		want      []siteapi.EntityID
	}{
		"no sort":                      {want: forward},
		"no sort, ascending":           {direction: ascending, want: forward},
		"last change":                  {sort: byChange, want: backward},
		"last change, oldest first":    {sort: byChange, direction: ascending, want: forward},
		"creation":                     {sort: byCreation, want: backward},
		"creation, oldest first":       {sort: byCreation, direction: ascending, want: forward},
		"name":                         {sort: byName, want: forward},
		"name, from the last to first": {sort: byName, direction: descending, want: backward},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Sort: tc.sort, Direction: tc.direction}

			list, err := dan.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, automationIDs(list.Items))
		})
	}
}

// The list searches the whole collection by a part of the name, ignoring case, and its total counts
// what the search keeps.
func TestSiteAutomationsListSearchesByName(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Search: siteapi.NewOptString("PROBE G")}

	list, err := dan.SiteAutomationsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationDuffInactiveID)}, automationIDs(list.Items))
	assert.Equal(t, int32(1), list.TotalItems)
}

// The list keeps one state on request: Draft until the first publish, then Active or Inactive.
func TestSiteAutomationsListFiltersByState(t *testing.T) {
	for name, tc := range map[string]struct {
		state siteapi.SiteAutomationState
		want  int64
	}{
		"never published": {siteapi.SiteAutomationStateDraft, fixtures.AutomationDuffDraftID},
		"enrolling":       {siteapi.SiteAutomationStateActive, fixtures.AutomationDuffActiveID},
		"paused":          {siteapi.SiteAutomationStateInactive, fixtures.AutomationDuffInactiveID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), State: []siteapi.SiteAutomationState{tc.state}}

			list, err := dan.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.EntityID{eid(tc.want)}, automationIDs(list.Items))
			assert.Equal(t, int32(1), list.TotalItems)
		})
	}
}

// Editing an Automation moves it to the top of the order by the last change, while the creation order
// stays.
func TestSiteAutomationsListMovesAnEditedOneToTheTop(t *testing.T) {
	draft, active, inactive := eid(fixtures.AutomationDuffDraftID), eid(fixtures.AutomationDuffActiveID), eid(fixtures.AutomationDuffInactiveID)
	for name, tc := range map[string]struct {
		sort siteapi.SiteAutomationsSort
		want []siteapi.EntityID
	}{
		"last change": {siteapi.SiteAutomationsSortUpdatedAt, []siteapi.EntityID{draft, inactive, active}},
		"creation":    {siteapi.SiteAutomationsSortCreatedAt, []siteapi.EntityID{inactive, active, draft}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Sort: siteapi.NewOptSiteAutomationsSort(tc.sort)}
			// test writes: the edit is part of the rule under test: what it records of the last change is what the list then orders by
			_, err := testhelper.Module[*automations.Module](env).Update(t.Context(), scoped.New(env.DB, fixtures.DuffID),
				fixtures.AutomationDuffDraftID, automations.UpdateInput{Name: new("List probe alpha, edited")})
			require.NoError(t, err)

			list, err := dan.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, automationIDs(list.Items))
		})
	}
}

// A job's write, an Enrollment made through the Rule path, moves no row: it is written to a table of
// its own and not to the Automation.
func TestSiteAutomationsListIsNotMovedByAnEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Sort: siteapi.NewOptSiteAutomationsSort(siteapi.SiteAutomationsSortUpdatedAt)}
	// test writes: the job's Enrollment is part of the rule under test: it records no change of the Automation the list orders by
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), scoped.New(env.DB, fixtures.DuffID),
		automations.EnrollOnRuleInput{AutomationID: fixtures.AutomationDuffActiveID, ContactID: fixtures.ContactDuffPlainGbID})
	require.NoError(t, err)
	require.True(t, made.Enrolled)

	list, err := dan.SiteAutomationsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.AutomationDuffInactiveID), eid(fixtures.AutomationDuffActiveID), eid(fixtures.AutomationDuffDraftID)},
		automationIDs(list.Items))
}

// The list keeps, on request, the Automations whose live version has an email step in any of its
// paths: the Automations a member may record an opt-out of. Meridian's draft-only Automation has its
// email step in the draft alone, its HTTP and Tags one names "email" only in a body and a Tag, its
// inactive ones still have theirs, and its archived one is not listed at all; Vantage's split
// Automation has its email step inside a Split's path, and its other one only a wait.
func TestSiteAutomationsListKeepsThoseThatSendEmail(t *testing.T) {
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		want        []siteapi.EntityID
	}{
		"in the root path": {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, []siteapi.EntityID{
			eid(fixtures.AutomationMeridianWelcomeID), eid(fixtures.AutomationMeridianViaRelayID), eid(fixtures.AutomationMeridianInactiveID),
			eid(fixtures.AutomationMeridianEnrolledID), eid(fixtures.AutomationMeridianStoppedID),
		}},
		"in a path of a Split": {fixtures.VantageOwnerVeraEmail, fixtures.VantageID, []siteapi.EntityID{eid(fixtures.AutomationVantageSplitEmailID)}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(tc.workspaceID), SendsEmail: siteapi.NewOptBool(true)}

			list, err := owner.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, automationIDs(list.Items))
		})
	}
}

// The list counts each row's Enrollments (ADR 0209): the active ones now, those that began in the
// last 7 days and those that ended failed in them. Beta has two active, three began inside the week
// and two failed inside it (the one that ended 10 days ago is out). An Automation never published has
// no counts, and an archived one no failed count.
func TestSiteAutomationsListCountsTheEnrollmentsOfEachRow(t *testing.T) {
	for name, tc := range map[string]struct {
		archived bool
		want     map[siteapi.EntityID]siteapi.NilAutomationEnrollmentCounts
	}{
		"kept": {false, map[siteapi.EntityID]siteapi.NilAutomationEnrollmentCounts{
			eid(fixtures.AutomationDuffDraftID):    {Null: true},
			eid(fixtures.AutomationDuffActiveID):   siteapi.NewNilAutomationEnrollmentCounts(siteapi.AutomationEnrollmentCounts{InProgress: 2, Entered: 3, Failed: 2}),
			eid(fixtures.AutomationDuffInactiveID): siteapi.NewNilAutomationEnrollmentCounts(siteapi.AutomationEnrollmentCounts{}),
		}},
		"archived": {true, map[siteapi.EntityID]siteapi.NilAutomationEnrollmentCounts{
			eid(fixtures.AutomationDuffArchivedID): siteapi.NewNilAutomationEnrollmentCounts(siteapi.AutomationEnrollmentCounts{InProgress: 1, Entered: 2, Failed: 0}),
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Archived: siteapi.NewOptBool(tc.archived)}

			list, err := dan.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			counts := lo.SliceToMap(list.Items, func(a siteapi.SiteAutomationResource) (siteapi.EntityID, siteapi.NilAutomationEnrollmentCounts) {
				return a.ID, a.Counts
			})
			assert.Equal(t, tc.want, counts)
		})
	}
}

// The failed count of the list is the one Needs attention reports of the same Automation.
func TestSiteAttentionCountsTheFailedEnrollmentsTheListCounts(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.DuffID)}

	attention, err := dan.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindEnrollmentsFailed, fixtures.AutomationDuffActiveID)
	require.True(t, ok)
	assert.Equal(t, int32(2), item.Count)
}

// An active Automation whose send would be held shows its hold reason on the list (ADR 0209). An
// inactive or archived one has none, and neither has an active one with no email step or with one in
// the draft alone. Meridian's welcome goes through the default, whose domain is unverified, and the
// other two through the stopped relay.
func TestSiteAutomationsListGivesTheHoldReasonOfAnActiveAutomationThatCannotSend(t *testing.T) {
	for name, tc := range map[string]struct {
		archived bool
		want     map[siteapi.EntityID]siteapi.NilHoldReason
	}{
		"kept": {false, map[siteapi.EntityID]siteapi.NilHoldReason{
			eid(fixtures.AutomationMeridianWelcomeID):   siteapi.NewNilHoldReason(siteapi.HoldReasonUnverifiedDomain),
			eid(fixtures.AutomationMeridianViaRelayID):  siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped),
			eid(fixtures.AutomationMeridianDraftOnlyID): {Null: true},
			eid(fixtures.AutomationMeridianNoEmailID):   {Null: true},
			eid(fixtures.AutomationMeridianInactiveID):  {Null: true},
			eid(fixtures.AutomationMeridianEnrolledID):  {Null: true},
			eid(fixtures.AutomationMeridianEmptyID):     {Null: true},
			eid(fixtures.AutomationMeridianStoppedID):   siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped),
		}},
		"archived": {true, map[siteapi.EntityID]siteapi.NilHoldReason{eid(fixtures.AutomationMeridianArchivedID): {Null: true}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.MeridianID), Archived: siteapi.NewOptBool(tc.archived)}

			list, err := mona.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, automationHoldReasons(list.Items))
		})
	}
}

// automationHoldReasons are the hold reasons of listed Automations by their ids.
func automationHoldReasons(items []siteapi.SiteAutomationResource) map[siteapi.EntityID]siteapi.NilHoldReason {
	return lo.SliceToMap(items, func(a siteapi.SiteAutomationResource) (siteapi.EntityID, siteapi.NilHoldReason) {
		return a.ID, a.HoldReason
	})
}

// The rows with a hold reason are the Automations Needs attention lists as unable to send, with the
// same reason.
func TestSiteAttentionListsTheAutomationsWithAHoldReason(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.MeridianID)}

	attention, err := mona.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	cannotSend := lo.Filter(attention.Items, func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindAutomationCannotSend
	})
	reasons := lo.SliceToMap(cannotSend, func(i siteapi.SiteAttentionItem) (siteapi.EntityID, siteapi.NilHoldReason) {
		return testhelper.AttentionSubjectOf(&i.Subject.Value).ID, i.HoldReason
	})
	assert.Equal(t, map[siteapi.EntityID]siteapi.NilHoldReason{
		eid(fixtures.AutomationMeridianWelcomeID):  siteapi.NewNilHoldReason(siteapi.HoldReasonUnverifiedDomain),
		eid(fixtures.AutomationMeridianViaRelayID): siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped),
		eid(fixtures.AutomationMeridianStoppedID):  siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped),
	}, reasons)
}

// Filtering by Active still lists an Automation that cannot send: it has no state of its own.
func TestSiteAutomationsListFilteredByActiveKeepsAnAutomationThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.MeridianID), State: []siteapi.SiteAutomationState{siteapi.SiteAutomationStateActive}}

	list, err := mona.SiteAutomationsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{
		eid(fixtures.AutomationMeridianWelcomeID), eid(fixtures.AutomationMeridianViaRelayID), eid(fixtures.AutomationMeridianDraftOnlyID),
		eid(fixtures.AutomationMeridianNoEmailID), eid(fixtures.AutomationMeridianEmptyID), eid(fixtures.AutomationMeridianStoppedID),
	}, automationIDs(list.Items))
}

// An Automation never published has no live version to hold a send, so no row of Duff's, the draft
// included, has a hold reason.
func TestSiteAutomationsListGivesNoHoldReasonToAnAutomationNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), State: []siteapi.SiteAutomationState{siteapi.SiteAutomationStateDraft}}

	list, err := dan.SiteAutomationsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, map[siteapi.EntityID]siteapi.NilHoldReason{eid(fixtures.AutomationDuffDraftID): {Null: true}}, automationHoldReasons(list.Items))
}
