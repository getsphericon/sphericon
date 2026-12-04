package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// stepTypes are the kinds of an Automation path's steps, in their order.
func stepTypes(steps []siteapi.AutomationStep) []siteapi.AutomationStepSumType {
	return lo.Map(steps, func(step siteapi.AutomationStep, _ int) siteapi.AutomationStepSumType { return step.OneOf.Type })
}

func TestSiteAutomationsCRUDPublishAndDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name:    "Welcome series",
		Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(
			siteapi.EmailStepInput{Subject: "Hi", Body: siteapi.NewOptString("<p></p>")},
			siteapi.WaitStepInput{Seconds: 3600},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	assert.Equal(t, "Welcome series", res.Name)
	assert.Equal(t, siteapi.AutomationStatusInactive, res.Status)
	assert.Equal(t, systemevent.ContactCreated, res.Draft.Value.Trigger.OneOf.EventTrigger.Action)

	// Steps round-trip through the typed contract (stored as the executor's JSON
	// string, decoded back into the typed DTO).
	steps := res.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum}, types)
	assert.Equal(t, "Hi", steps[0].OneOf.EmailStep.Subject)
	assert.Equal(t, int32(3600), steps[1].OneOf.WaitStep.Seconds)

	// Publish / deactivate flip the status.
	act, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID)))}, siteapi.SiteAutomationsPublishParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	actRes := act
	assert.Equal(t, siteapi.AutomationStatusActive, actRes.Status)

	deact, err := c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	deactRes := deact
	assert.Equal(t, siteapi.AutomationStatusInactive, deactRes.Status)

	// Fetch the created automation back by id (selection by key).
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)

	// Update renames.
	upd, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID)))),
		Name: siteapi.NewOptName("Onboarding"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	updRes := upd
	assert.Equal(t, "Onboarding", updRes.Name)

	// Archive: it is kept, and a fetch by id still reads it, archived.
	_, err = c.SiteAutomationsArchive(ctx, siteapi.SiteAutomationsArchiveParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)

	kept, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	keptRes := kept
	assert.False(t, keptRes.ArchivedAt.IsNull())
}
