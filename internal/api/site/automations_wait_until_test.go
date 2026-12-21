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

const waitUntilStepID = "6c1f3a2e-8d4b-4e5f-9a7c-1b2d3e4f5a11"

// createWaitUntil creates an Automation in Acme whose root path holds the Wait until written as
// doc.
func createWaitUntil(t *testing.T, c *siteapi.Client, doc string) (*siteapi.SiteAutomationResource, error) {
	t.Helper()
	// test writes: creating the wait-until Automation is the operation under test: every caller asserts what it keeps or the refusal of a malformed step
	return c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Mornings", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(testhelper.SiteWaitUntil(t, doc)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

// A Wait until round-trips through /site (ADR 0126): read, sent back as read and read again, it is
// the Step that was written.
func TestSiteAutomationKeepsAWaitUntilThroughASaveOfWhatWasRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	written := `{"id":"` + waitUntilStepID + `","type":"wait_until",` +
		`"until":{"form":"time_of_day","localTime":"10:00","weekdays":["tuesday"]}}`
	created, err := createWaitUntil(t, c, written)
	require.NoError(t, err)

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: siteapi.NewOptAutomationPathInput(testhelper.Resend[siteapi.AutomationPathInput](t, &created.Draft.Value.Steps)),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)

	steps := got.Draft.Value.Steps.Steps
	ids := siteStepIDs(got.Draft.Value.Steps)
	require.Equal(t, []string{waitUntilStepID}, ids)
	require.Equal(t, siteapi.WaitUntilStepAutomationStepSum, steps[0].OneOf.Type)
	stored := testhelper.JSONOf(t, &steps[0].OneOf.WaitUntilStep)
	assert.JSONEq(t, written, stored)
}

// A local time not written HH:MM is refused by the contract (400); a repeated weekday by the save
// (400), naming the Step.
func TestSiteAutomationRefusesAMalformedWaitUntil(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, malformed := createWaitUntil(t, c, `{"type":"wait_until","until":{"form":"time_of_day","localTime":"9:00"}}`)
	_, repeated := createWaitUntil(t, c, `{"id":"`+waitUntilStepID+`","type":"wait_until",`+
		`"until":{"form":"time_of_day","localTime":"09:00","weekdays":["friday","friday"]}}`)

	testhelper.SiteRefusal(t, malformed, http.StatusBadRequest)
	refused := testhelper.SiteRefusal(t, repeated, http.StatusBadRequest)
	detail := testhelper.SiteMessage(refused)
	assert.Contains(t, detail, waitUntilStepID)
	assert.Contains(t, detail, "(wait_until)")
}

// A Wait until on a date round-trips through /site as the console sends back what it read (ADR
// 0126); one naming a Custom field the catalogue lacks is refused by the save (400), naming the
// Step.
func TestSiteAutomationKeepsAWaitUntilOnADateAndRefusesAnUnknownField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	written := `{"id":"` + waitUntilStepID + `","type":"wait_until",` +
		`"until":{"form":"date","field":{"kind":"customField","key":"trial_ends_at"},"recurrence":"yearly","offsetDays":-3,"localTime":"10:00"}}`
	created, err := createWaitUntil(t, c, written)
	require.NoError(t, err)

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: siteapi.NewOptAutomationPathInput(testhelper.Resend[siteapi.AutomationPathInput](t, &created.Draft.Value.Steps)),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	_, unknown := createWaitUntil(t, c, `{"id":"`+waitUntilStepID+`","type":"wait_until",`+
		`"until":{"form":"date","field":{"kind":"customField","key":"renews_on"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}}`)

	steps := got.Draft.Value.Steps.Steps
	ids := siteStepIDs(got.Draft.Value.Steps)
	require.Equal(t, []string{waitUntilStepID}, ids)
	stored := testhelper.JSONOf(t, &steps[0].OneOf.WaitUntilStep)
	assert.JSONEq(t, written, stored)
	refused := testhelper.SiteRefusal(t, unknown, http.StatusBadRequest)
	detail := testhelper.SiteMessage(refused)
	assert.Contains(t, detail, waitUntilStepID)
	assert.Contains(t, detail, "renews_on")
	// Placed at the field of the Step it is about, where the console shows it under the input, it says
	// why alone.
	assert.Equal(t, map[string]string{"steps.steps[0].until.field": `the Workspace has no Custom field "renews_on"`}, map[string]string(refused.Fields))
}
