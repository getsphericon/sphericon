package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The resource reads the live version and the draft side by side (ADR 0065). An Update writes the
// draft only; Publish makes it live, and with no draft it resumes the live version as it was; a
// Revert with no draft above a live version is a 409.
func TestSiteAutomationsReadLiveAndDraftAndUpdateWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := idStr(fixtures.AutomationHoldDemoID)
	get := func() *siteapi.SiteAutomationResource {
		t.Helper()
		res, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: id})
		require.NoError(t, err)
		got := res
		return got
	}

	draftOnly, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{
		WorkspaceID: workspaceID, AutomationID: idStr(fixtures.AutomationWinBackID),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, draftOnly.PublicationDecision)

	before := get()
	assert.EqualValues(t, 1, before.Live.Value.Number)
	assert.Equal(t, siteapi.SitePublicationDecisionNothingToPublish, before.PublicationDecision)
	assert.True(t, before.Draft.Null, "a published Automation with no edit has no draft")

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name:    siteapi.NewOptName("Hold demo, edited"),
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("hold_demo_v2")),
		Steps:   testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)
	edited := get()
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, edited.PublicationDecision)
	assert.Equal(t, "Hold demo, edited", edited.Name, "the name is not versioned")
	assert.Equal(t, before.Live.Value, edited.Live.Value, "the live version is untouched")
	assert.EqualValues(t, 2, edited.Draft.Value.Number)
	assert.Equal(t, "hold_demo_v2", edited.Draft.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	draftSteps := edited.Draft.Value.Steps.Steps
	draftTypes := stepTypes(draftSteps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum}, draftTypes)
	assert.EqualValues(t, 60, draftSteps[0].OneOf.WaitStep.Seconds)

	reviewed := automationReview(t, env, fixtures.AutomationHoldDemoID)
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, reviewed.PublicationDecision)
	changed, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("Changed after review"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: reviewed.Revision}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, before.Live.Value, get().Live.Value)
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: changed.Revision}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)
	published := get()
	assert.Equal(t, edited.Draft.Value, published.Live.Value, "the draft became live")
	assert.True(t, published.Draft.Null)

	paused, err := c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, paused.PublicationDecision)
	resumeReview := automationReview(t, env, fixtures.AutomationHoldDemoID)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, resumeReview.PublicationDecision)
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: resumeReview.Revision}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)
	resumed := get()
	assert.Equal(t, siteapi.AutomationActivityStateActive, resumed.ActivityState)
	assert.Equal(t, published.Live.Value, resumed.Live.Value, "Publish without a draft resumes the live version")

	_, err = c.SiteAutomationsRevert(ctx, siteapi.SiteAutomationsRevertParams{WorkspaceID: workspaceID, AutomationID: id})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "no unpublished changes to revert", testhelper.SiteMessage(refused))
}
