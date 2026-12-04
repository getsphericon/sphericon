package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// siteEmailStepVia is an email step through the Integration id names; an unset one is the default.
func siteEmailStepVia(id siteapi.OptNilEntityId) siteapi.EmailStepInput {
	return siteapi.EmailStepInput{Subject: "Hi", Body: siteapi.NewOptString("<p>Hi</p>"), IntegrationId: id}
}

// Each email step names the Integration it sends through (ADR 0081): it is saved with the step and
// read back on it, a step that names none sends through the default, and steps rewritten without
// it go back to the default.
func TestSiteAutomationStepsNameTheirIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	mailgun := siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationAcmeMailgunID))

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Onboarding", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(siteEmailStepVia(mailgun), siteEmailStepVia(siteapi.OptNilEntityId{})),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: res.ID}
	renamed, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(params.ID)))), Name: siteapi.NewOptName("Renamed")}, params)
	require.NoError(t, err)
	kept := renamed
	rewritten, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(params.ID)))),
		Steps: testhelper.SitePathEdit(siteEmailStepVia(siteapi.OptNilEntityId{})),
	}, params)
	require.NoError(t, err)
	back := rewritten

	first, after := res.Draft.Value.Steps.Steps, back.Draft.Value.Steps.Steps
	firstVia := lo.Map(first, func(step siteapi.AutomationStep, _ int) siteapi.EntityId {
		return step.OneOf.EmailStep.IntegrationId.Or(0)
	})
	require.Equal(t, []siteapi.EntityId{idStr(fixtures.IntegrationAcmeMailgunID), 0}, firstVia,
		"the first step through the relay, the second step through the default")
	assert.Equal(t, res.Draft.Value.Steps, kept.Draft.Value.Steps, "an update that leaves the steps out keeps them")
	afterVia := lo.Map(after, func(step siteapi.AutomationStep, _ int) siteapi.EntityId {
		return step.OneOf.EmailStep.IntegrationId.Or(0)
	})
	require.Equal(t, []siteapi.EntityId{0}, afterVia, "a step written without one goes back to the default")
}

// A step's Integration that does not exist in the Workspace is a 422 and stores nothing.
func TestSiteAutomationsRefuseAStepsUnknownIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	steps := testhelper.SitePathEdit(siteEmailStepVia(siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationGlobexID)))) // another Workspace's
	draftBefore := env.DB.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesDraftVersionID).Steps

	_, create := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "x", Trigger: testhelper.SiteTrigger("signup"), Steps: steps},
		siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	_, update := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(idStr(fixtures.AutomationWelcomeSeriesID))))), Steps: steps},
		siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: idStr(fixtures.AutomationWelcomeSeriesID)})

	testhelper.SiteRefusal(t, create, http.StatusUnprocessableEntity)
	testhelper.SiteRefusal(t, update, http.StatusUnprocessableEntity)
	assert.False(t, env.DB.Automation.Query().Where(automation.Name("x")).ExistX(ctx), "a refused create stores nothing")
	assert.Equal(t, draftBefore, env.DB.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesDraftVersionID).Steps, "a refused update changes nothing")
}
