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
func siteEmailStepVia(id siteapi.OptNilEntityID) siteapi.EmailStepInput {
	return siteapi.EmailStepInput{Subject: "Hi", Doc: siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hi")), IntegrationID: id}
}

// Each email step names the Integration it sends through (ADR 0081): it is saved with the step and
// read back on it, a step that names none sends through the default, and steps rewritten without
// it go back to the default.
func TestSiteAutomationStepsNameTheirIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	mailgun := siteapi.NewOptNilEntityID(idStr(fixtures.IntegrationAcmeMailgunID))

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Onboarding", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(siteEmailStepVia(mailgun), siteEmailStepVia(siteapi.OptNilEntityID{})),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: res.ID}
	renamed, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")}, params)
	require.NoError(t, err)
	kept := renamed
	rewritten, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(siteEmailStepVia(siteapi.OptNilEntityID{})),
	}, params)
	require.NoError(t, err)
	back := rewritten

	first, after := res.Draft.Value.Steps.Steps, back.Draft.Value.Steps.Steps
	firstVia := lo.Map(first, func(step siteapi.AutomationStep, _ int) siteapi.EntityID {
		return step.OneOf.EmailStep.IntegrationID.Or(testhelper.EID[siteapi.EntityID](0))
	})
	require.Equal(t, []siteapi.EntityID{idStr(fixtures.IntegrationAcmeMailgunID), testhelper.EID[siteapi.EntityID](0)}, firstVia,
		"the first step through the relay, the second step through the default")
	assert.Equal(t, res.Draft.Value.Steps, kept.Draft.Value.Steps, "an update that leaves the steps out keeps them")
	afterVia := lo.Map(after, func(step siteapi.AutomationStep, _ int) siteapi.EntityID {
		return step.OneOf.EmailStep.IntegrationID.Or(testhelper.EID[siteapi.EntityID](0))
	})
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](0)}, afterVia, "a step written without one goes back to the default")
}

// A step's Integration that does not exist in the Workspace is a 400 and stores nothing.
func TestSiteAutomationsRefuseAStepsUnknownIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	steps := testhelper.SitePathEdit(siteEmailStepVia(siteapi.NewOptNilEntityID(idStr(fixtures.IntegrationGlobexID)))) // another Workspace's
	draftBefore := env.Unscoped.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesDraftVersionID).Steps

	_, create := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "x", Trigger: testhelper.SiteTrigger("signup"), Steps: steps},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	_, update := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: steps},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: idStr(fixtures.AutomationWelcomeSeriesID)})

	testhelper.SiteRefusal(t, create, http.StatusBadRequest)
	testhelper.SiteRefusal(t, update, http.StatusBadRequest)
	assert.False(t, env.Unscoped.Automation.Query().Where(automation.Name("x")).ExistX(ctx), "a refused create stores nothing")
	assert.Equal(t, draftBefore, env.Unscoped.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesDraftVersionID).Steps, "a refused update changes nothing")
}
