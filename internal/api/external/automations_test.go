package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The SxCursor Workspace holds three Automations and an archived one: the list serves the three
// ascending by id and leaves the archived one out, and a page of one starts with the first and counts the rest in its totals.
func TestExternalAutomationsListAscendingByIDWithoutTheArchived(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SxCursorID, apitokens.ScopeAutomationsRead))

	list, err := c.AutomationsList(ctx, externalapi.AutomationsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	listedIDs := lo.Map(list.Items, func(a externalapi.AutomationResource, _ int) int64 { return testhelper.Key(a.ID) })
	assert.Equal(t, []int64{fixtures.SxCursorAutomationAID, fixtures.SxCursorAutomationBID, fixtures.SxCursorAutomationCID}, listedIDs,
		"the Automations, ascending by id, with the archived one left out")

	first, err := c.AutomationsList(ctx, externalapi.AutomationsListParams{PageSize: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	firstIDs := lo.Map(first.Items, func(a externalapi.AutomationResource, _ int) int64 { return testhelper.Key(a.ID) })
	assert.Equal(t, []int64{fixtures.SxCursorAutomationAID}, firstIDs, "a page of one is the first")
	assert.Equal(t, int32(3), first.TotalItems, "the totals count the three kept Automations")
	assert.Equal(t, int32(3), first.TotalPages)
}

// Fixture automation AutomationWelcomeSeries is active with email, wait, email steps live and a
// draft that rewords the first email; AutomationTagOnEngagement carries apply_tag and remove_tag
// steps.
func TestExternalAutomationsRead(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	a, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)})
	require.NoError(t, err)
	assert.Equal(t, "Welcome series", a.Response.Name)
	assert.Equal(t, externalapi.AutomationActivityStateActive, a.Response.ActivityState)
	live, draft := a.Response.Live.Value, a.Response.Draft.Value
	liveTypes := stepTypes(live.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitStepAutomationStepSum, externalapi.EmailStepAutomationStepSum}, liveTypes)
	assert.EqualValues(t, 1, live.Number)
	assert.Equal(t, "signup", live.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	assert.Equal(t, "Welcome to CodeBasics", live.Steps.Steps[0].OneOf.EmailStep.Subject)
	assert.EqualValues(t, 86400, live.Steps.Steps[1].OneOf.WaitStep.Seconds)
	assert.EqualValues(t, 2, draft.Number, "the draft is the version above live")
	assert.Equal(t, "Welcome aboard CodeBasics", draft.Steps.Steps[0].OneOf.EmailStep.Subject)

	tagged, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationTagOnEngagementID)})
	require.NoError(t, err)
	steps := tagged.Response.Live.Value.Steps.Steps
	taggedTypes := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.RemoveTagStepAutomationStepSum}, taggedTypes)
	assert.Equal(t, "engaged", steps[0].OneOf.ApplyTagStep.Tag)

	_, err = c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	denied := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = denied.AutomationsList(ctx, externalapi.AutomationsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Created automations are always inactive, even for a token that may publish; steps
// are validated; update and delete are workspace-scoped.
func TestExternalAutomationsCreateUpdateDelete(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)

	a, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name:    "Tag newcomers",
		Trigger: testhelper.ExternalTrigger("newcomer"),
		Steps: testhelper.ExternalPathEdit(
			externalapi.ApplyTagStepInput{Tag: "newcomer"},
			externalapi.WaitStepInput{Seconds: 60},
		),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateInactive, a.Response.ActivityState)
	assert.True(t, a.Response.Live.Null, "nothing is live until it is published")
	createdTypes := stepTypes(a.Response.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, createdTypes)
	assert.Equal(t, "newcomer", a.Response.Draft.Value.Steps.Steps[0].OneOf.ApplyTagStep.Tag)

	_, err = c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Bad", Trigger: testhelper.ExternalTrigger("x"),
		Steps: testhelper.ExternalPathEdit(externalapi.ApplyTagStepInput{Tag: "  "}),
	}, externalapi.AutomationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	updated, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("Tag newcomers 2"),
		Steps: testhelper.ExternalPathEdit(externalapi.RemoveTagStepInput{Tag: "vip"}),
	}, externalapi.AutomationsUpdateParams{AutomationID: a.Response.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(a.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, "Tag newcomers 2", updated.Response.Name)
	updatedTypes := stepTypes(updated.Response.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.RemoveTagStepAutomationStepSum}, updatedTypes)

	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(externalapi.WaitStepInput{Seconds: -1})}, externalapi.AutomationsUpdateParams{AutomationID: a.Response.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(a.Response.ID)))})
	// A negative wait is out of the contract's bound, refused as the body is read.
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: a.Response.ID})
	require.NoError(t, err, "a never-published automation is archived")
	_, err = c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: a.Response.ID})
	require.NoError(t, err, "archiving it again changes nothing")

	readOnly := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	_, err = readOnly.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{Name: "x", Trigger: testhelper.ExternalTrigger("y")}, externalapi.AutomationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Publish needs automations:publish, which authoring scopes never imply (ADR 0016, ADR 0065).
// AutomationWinBack is inactive.
func TestExternalAutomationsPublishNeedsThePublishScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.AutomationWinBackID)

	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	_, err := authoring.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	still, err := authoring.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateInactive, still.Response.ActivityState)

	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	on, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateActive, on.Response.ActivityState)
	read, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateActive, read.Response.ActivityState)

	_, err = c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: entityIDString(999999), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, int64(999999)))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// Deactivate ends the active Enrollments and stops new ones (ADR 0212), and it answers how many it
// ended. It only narrows reach, so it is authoring: automations:write is enough, and the publish
// scope alone is not. AutomationWelcomeSeries is active, with three active Enrollments.
func TestExternalAutomationsDeactivateNeedsOnlyTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.AutomationWelcomeSeriesID)

	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	_, err := publisher.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{AutomationID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	off, err := authoring.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{AutomationID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateInactive, off.Response.ActivityState)
	assert.Equal(t, externalapi.NewOptInt32(3), off.Response.Ended, "the three Enrollments the fixtures hold active")
}
