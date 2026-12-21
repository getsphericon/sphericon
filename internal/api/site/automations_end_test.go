package site_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

var endStepID = automationstep.MustParseID("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e71")

// An End is a Step of its own with no fields but its id (ADR 0124): a version that ends its path
// with one keeps it through a save, a read and the next save that sends it back.
func TestSiteAutomationKeepsAnEndThatFinishesItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Ends", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(
			siteapi.WaitStepInput{Seconds: 60},
			siteapi.EndStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(endStepID))},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	resent := testhelper.SitePath(
		siteapi.ApplyTagStepInput{Tag: "ending"},
		siteapi.EndStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(endStepID))},
	)
	resent.ID = siteapi.NewOptStepID(created.Draft.Value.Steps.ID)
	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: siteapi.NewOptAutomationPathInput(resent),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)

	steps := got.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.ApplyTagStepAutomationStepSum, siteapi.EndStepAutomationStepSum}, types)
	assert.Equal(t, []string{siteStepIDs(got.Draft.Value.Steps)[0], endStepID.String()}, siteStepIDs(got.Draft.Value.Steps))
}

// An End finishes its path, so a Step after it in the same path refuses the save, naming that
// Step by its id and kind.
func TestSiteAutomationRefusesAStepAfterAnEnd(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	after := "0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e72"

	_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "After the end", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(
			siteapi.EndStepInput{},
			siteapi.ApplyTagStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(after))), Tag: "never"},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	detail := testhelper.SiteMessage(refused)
	assert.Contains(t, detail, after)
	assert.Contains(t, detail, "apply_tag")
}
