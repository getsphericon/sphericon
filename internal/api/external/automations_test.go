package external_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The SxCursor Workspace holds three Automations and an archived one: the list serves the three
// ascending by id and leaves the archived one out, and a page of one starts with the first and counts
// the rest in its totals.
func TestExternalAutomationsListAscendingByIDWithoutTheArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SxCursorID, apitokens.ScopeAutomationsRead))
	all := []int64{fixtures.SxCursorAutomationAID, fixtures.SxCursorAutomationBID, fixtures.SxCursorAutomationCID}
	for name, tc := range map[string]struct {
		pageSize, pages int32
		ids             []int64
	}{
		"every one of them": {100, 1, all},
		"a page of one":     {1, 3, all[:1]},
	} {
		t.Run(name, func(t *testing.T) {
			list, err := c.AutomationsList(t.Context(), externalapi.AutomationsListParams{PageSize: externalapi.NewOptInt32(tc.pageSize)})

			require.NoError(t, err)
			ids := lo.Map(list.Items, func(a externalapi.AutomationSummary, _ int) int64 { return testhelper.Key(a.ID) })
			assert.Equal(t, tc.ids, ids)
			assert.Equal(t, int32(3), list.TotalItems)
			assert.Equal(t, tc.pages, list.TotalPages)
		})
	}
}

// Fixture automation AutomationWelcomeSeries is active with email, wait, email steps live and a
// draft that rewords the first email.
func TestExternalAutomationsReadTheLiveVersionAndTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)}

	a, err := c.AutomationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "Welcome series", a.Response.Name)
	assert.Equal(t, externalapi.AutomationActivityStateActive, a.Response.ActivityState)
	live, draft := a.Response.Live.Value, a.Response.Draft.Value
	liveTypes := stepTypes(live.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitStepAutomationStepSum, externalapi.EmailStepAutomationStepSum}, liveTypes)
	assert.Equal(t, int32(1), live.Number)
	assert.Equal(t, "signup", live.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	assert.Equal(t, "Welcome to CodeBasics", live.Steps.Steps[0].OneOf.EmailStep.Subject)
	assert.EqualValues(t, 86400, live.Steps.Steps[1].OneOf.WaitStep.Seconds)
	assert.Equal(t, int32(2), draft.Number, "the draft is the version above live")
	assert.Equal(t, "Welcome aboard CodeBasics", draft.Steps.Steps[0].OneOf.EmailStep.Subject)
}

// AutomationTagOnEngagement carries apply_tag and remove_tag steps.
func TestExternalAutomationsReadTagSteps(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationTagOnEngagementID)}

	tagged, err := c.AutomationsGet(t.Context(), params)

	require.NoError(t, err)
	steps := tagged.Response.Live.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.RemoveTagStepAutomationStepSum}, types)
	assert.Equal(t, "engaged", steps[0].OneOf.ApplyTagStep.Tag)
}

func TestExternalAutomationsReadNeedsTheAutomationsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.AutomationsList(t.Context(), externalapi.AutomationsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Created automations are always inactive, even for a token that may publish.
func TestExternalAutomationsCreateIsInactive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	form := &externalapi.CreateAutomationInput{
		Name:    "Tag newcomers",
		Trigger: testhelper.ExternalTrigger("newcomer"),
		Steps: testhelper.ExternalPathEdit(
			externalapi.ApplyTagStepInput{Tag: "newcomer"},
			externalapi.WaitStepInput{Seconds: 60},
		),
	}

	a, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateInactive, a.Response.ActivityState)
	assert.True(t, a.Response.Live.Null, "nothing is live until it is published")
	types := stepTypes(a.Response.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, types)
	assert.Equal(t, "newcomer", a.Response.Draft.Value.Steps.Steps[0].OneOf.ApplyTagStep.Tag)
	assertStoredAutomation(t, env, &a.Response, "Tag newcomers")
}

func TestExternalAutomationsCreateRefusesABlankTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateAutomationInput{
		Name: "Bad", Trigger: testhelper.ExternalTrigger("x"),
		Steps: testhelper.ExternalPathEdit(externalapi.ApplyTagStepInput{Tag: "  "}),
	}

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Bad")
}

func TestExternalAutomationsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("Win back 2"),
		Steps: testhelper.ExternalPathEdit(externalapi.RemoveTagStepInput{Tag: "vip"}),
	}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}

	updated, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Win back 2", updated.Response.Name)
	types := stepTypes(updated.Response.Draft.Value.Steps.Steps)
	assert.Equal(t, []externalapi.AutomationStepSumType{externalapi.RemoveTagStepAutomationStepSum}, types)
	assertStoredAutomation(t, env, &updated.Response, "Win back 2")
}

// An Automation that was never published is archived like any other.
func TestExternalAutomationsArchiveANeverPublishedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationWinBackID)}

	archived, err := c.AutomationsArchive(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
}

func TestExternalAutomationsArchivingAnArchivedOneChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationArchivedID)}
	before := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)

	_, err := c.AutomationsArchive(t.Context(), params)

	require.NoError(t, err)
	after := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	assert.Equal(t, before.ArchivedAt, after.ArchivedAt)
}

func TestExternalAutomationsCreateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	form := &externalapi.CreateAutomationInput{Name: "x", Trigger: testhelper.ExternalTrigger("y")}

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "x")
}

// Publish needs automations:publish, which authoring scopes never imply (ADR 0016, ADR 0065).
// AutomationWinBack is inactive.
func TestExternalAutomationsPublishNeedsThePublishScope(t *testing.T) {
	env := testhelper.Setup(t)
	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}

	_, err := authoring.AutomationsPublish(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationWinBackID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// Deactivate ends the active Enrollments and stops new ones (ADR 0212), and it answers how many it
// ended. It only narrows reach, so it is authoring: automations:write is enough. AutomationWelcomeSeries
// is active, with three active Enrollments.
func TestExternalAutomationsDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsDeactivateParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)}

	off, err := authoring.AutomationsDeactivate(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateInactive, off.Response.ActivityState)
	assert.Equal(t, externalapi.NewOptInt32(3), off.Response.Ended, "the three Enrollments the fixtures hold active")
}

// The publish scope alone does not deactivate.
func TestExternalAutomationsDeactivateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsDeactivateParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)}

	_, err := publisher.AutomationsDeactivate(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationWelcomeSeriesID)
	assert.Equal(t, definitionstate.ActivityStateActive, stored.ActivityState)
}
