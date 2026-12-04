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
// Revert with no draft above a live version is a 422.
func TestSiteAutomationsReadLiveAndDraftAndUpdateWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	id := idStr(fixtures.AutomationHoldDemoID)
	get := func() *siteapi.SiteAutomationResource {
		t.Helper()
		res, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: workspaceID, ID: id})
		require.NoError(t, err)
		got := res
		return got
	}

	before := get()
	assert.EqualValues(t, 1, before.Live.Value.Number)
	assert.True(t, before.Draft.Null, "a published Automation with no edit has no draft")

	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(id)))),
		Name:    siteapi.NewOptName("Hold demo, edited"),
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("hold_demo_v2")),
		Steps:   testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	edited := get()
	assert.Equal(t, "Hold demo, edited", edited.Name, "the name is not versioned")
	assert.Equal(t, before.Live.Value, edited.Live.Value, "the live version is untouched")
	assert.EqualValues(t, 2, edited.Draft.Value.Number)
	assert.Equal(t, "hold_demo_v2", edited.Draft.Value.Trigger.OneOf.EventTrigger.Action)
	draftSteps := edited.Draft.Value.Steps.Steps
	draftTypes := stepTypes(draftSteps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum}, draftTypes)
	assert.EqualValues(t, 60, draftSteps[0].OneOf.WaitStep.Seconds)

	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, int64(id)))}, siteapi.SiteAutomationsPublishParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	published := get()
	assert.Equal(t, edited.Draft.Value, published.Live.Value, "the draft became live")
	assert.True(t, published.Draft.Null)

	_, err = c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, int64(id)))}, siteapi.SiteAutomationsPublishParams{WorkspaceId: workspaceID, ID: id})
	require.NoError(t, err)
	resumed := get()
	assert.Equal(t, siteapi.AutomationStatusActive, resumed.Status)
	assert.Equal(t, published.Live.Value, resumed.Live.Value, "Publish without a draft resumes the live version")

	_, err = c.SiteAutomationsRevert(ctx, &siteapi.SiteRevisionInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(id))))}, siteapi.SiteAutomationsRevertParams{WorkspaceId: workspaceID, ID: id})
	unprocessable := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Equal(t, "no unpublished changes to revert", unprocessable.Detail.Or(""))
}
