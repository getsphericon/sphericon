package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// againTrigger is an Event Trigger under `again` with the cooldown in hours, as the console's input
// gives it (ADR 0127, ADR 0206).
func againTrigger(action string, hours int32) siteapi.AutomationTriggerInput {
	return siteapi.AutomationTriggerInput{OneOf: siteapi.NewEventTriggerInputAutomationTriggerInputSum(siteapi.EventTriggerInput{
		Kind: siteapi.EventTriggerInputKindEvent, Selection: testhelper.SiteTrigger(action).OneOf.EventTriggerInput.Selection,
		EntryPolicy:   siteapi.NewOptEntryPolicy(siteapi.EntryPolicyAgain),
		CooldownHours: siteapi.NewOptEntryCooldownHours(siteapi.EntryCooldownHours(hours)),
	})}
}

// An Event Trigger's Entry policy and cooldown in hours are stored as sent and read back on the
// version, on create and on update; a Trigger written without them takes `once` and an hour.
func TestSiteEntryPolicyAndCooldownRoundTrip(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Post-purchase", Trigger: againTrigger("order.completed", 2)},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	read, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: created.ID})
	require.NoError(t, err)
	reset, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order.completed"))},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: created.ID})
	require.NoError(t, err)

	want := `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"again","cooldownHours":2,"enrollmentKey":""}`
	stored := testhelper.JSONOf(t, &read.Draft.Value.Trigger)
	assert.JSONEq(t, want, stored)
	replaced := testhelper.JSONOf(t, &reset.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":""}`, replaced,
		"a Trigger replaces its Entry policy with it")
}

// A cooldown under an hour is refused on save: the contract bounds it, so the body is a 400 naming
// the field.
func TestSiteRefusesACooldownUnderAnHour(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "Too often", Trigger: againTrigger("order.completed", 0)},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(problem), "cooldown")
}

// A Contact's Enrollments in an Automation that enrolled her twice are each listed with their
// ordinal (fixture Repeat purchase: Alice's two).
func TestSiteEnrollmentsShowTheirOrdinal(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	listed, err := c.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationRepeatPurchaseID),
	})
	require.NoError(t, err)

	ordinals := lo.SliceToMap(listed.Items, func(e siteapi.EnrollmentResource) (siteapi.EntityID, int32) { return e.ID, e.Ordinal })
	assert.Equal(t, map[siteapi.EntityID]int32{
		testhelper.EID[siteapi.EntityID](fixtures.AutomationRunRepeatPurchaseFirstID):  1,
		testhelper.EID[siteapi.EntityID](fixtures.AutomationRunRepeatPurchaseSecondID): 2,
	}, ordinals)
}
