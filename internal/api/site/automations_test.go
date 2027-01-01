package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// stepTypes are the kinds of an Automation path's steps, in their order.
func stepTypes(steps []siteapi.AutomationStep) []siteapi.AutomationStepSumType {
	return lo.Map(steps, func(step siteapi.AutomationStep, _ int) siteapi.AutomationStepSumType { return step.OneOf.Type })
}

// A new Automation is an inactive draft: it enrolls nobody until it is published.
func TestSiteAutomationsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Trigger = testhelper.SiteTrigger(systemevent.ContactCreated)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.Name), created.Name)
	assert.Equal(t, form.PublicName.Value, created.PublicName.Value)
	assert.Equal(t, siteapi.AutomationActivityStateInactive, created.ActivityState)
	assert.True(t, created.Live.Null)
	draft := created.Draft.Value
	assert.Equal(t, systemevent.ContactCreated, string(draft.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection.Action))
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum}, stepTypes(draft.Steps.Steps))
	assert.Equal(t, form.Steps.Value.Steps[0].OneOf.EmailStepInput.Subject, draft.Steps.Steps[0].OneOf.EmailStep.Subject)
	assert.Equal(t, int32(3600), draft.Steps.Steps[1].OneOf.WaitStep.Seconds)
}

// The name is not versioned: a rename shows at once, and the versions stay as they were.
func TestSiteAutomationsUpdateRenames(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationHoldDemoID)}
	form := &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Onboarding")}

	renamed, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Onboarding", renamed.Name)
	assert.Equal(t, int32(1), renamed.Live.Value.Number)
	assert.True(t, renamed.Draft.Null)
}

// A draft never published becomes the live version, and the Automation active.
func TestSiteAutomationsPublish(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	form := &siteapi.RevisionInput{Revision: 1}

	published, err := john.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationActivityStateActive, published.ActivityState)
	assert.Equal(t, int32(1), published.Live.Value.Number)
	assert.True(t, published.Draft.Null)
}

// A deactivated Automation keeps its live version, which Publish then resumes. The Hold demo has no
// Enrollment to end.
func TestSiteAutomationsDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationHoldDemoID)}

	paused, err := john.SiteAutomationsDeactivate(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationActivityStateInactive, paused.ActivityState)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, paused.PublicationDecision)
	assert.Equal(t, siteapi.NewOptInt32(0), paused.Ended)
}
