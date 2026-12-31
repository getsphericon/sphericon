package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// keyedTrigger is an Event Trigger keyed by the property (ADR 0165).
func keyedTrigger(action, key string) siteapi.AutomationTriggerInput {
	return siteapi.AutomationTriggerInput{OneOf: siteapi.NewEventTriggerInputAutomationTriggerInputSum(siteapi.EventTriggerInput{
		Kind: siteapi.EventTriggerInputKindEvent, Selection: testhelper.SiteTrigger(action).OneOf.EventTriggerInput.Selection, EnrollmentKey: siteapi.NewOptString(key),
	})}
}

// An Event Trigger's Enrollment key is stored as typed, trimmed, and read back on the version; a
// Trigger written without it removes it, and reads it empty.
func TestSiteEnrollmentKeyRoundTrip(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Post-purchase", Trigger: keyedTrigger("order.completed", " order_id ")},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	read, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: created.ID})
	require.NoError(t, err)
	unkeyed, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order.completed"))},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: created.ID})
	require.NoError(t, err)

	keyed := testhelper.JSONOf(t, &read.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":"order_id"}`, keyed)
	replaced := testhelper.JSONOf(t, &unkeyed.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":""}`, replaced,
		"a Trigger replaces its Enrollment key with it")
}

// A blank Enrollment key, as the frontend's input leaves it, is none (ADR 0206): it reads back empty.
func TestSiteTakesABlankEnrollmentKeyAsNone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "Keyless", Trigger: keyedTrigger("order.completed", "  ")},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	trigger := testhelper.JSONOf(t, &created.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":""}`, trigger)
}

// Each of a Contact's Enrollments in a keyed Automation shows its key value (fixture Order series:
// Alice's orders A and B).
func TestSiteEnrollmentsShowTheirKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	listed, err := c.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationOrderSeriesID),
	})
	require.NoError(t, err)

	keys := lo.SliceToMap(listed.Items, func(e siteapi.EnrollmentResource) (siteapi.EntityID, string) { return e.ID, e.KeyValue.Or("") })
	assert.Equal(t, map[siteapi.EntityID]string{
		testhelper.EID[siteapi.EntityID](fixtures.AutomationRunOrderSeriesAID): "A",
		testhelper.EID[siteapi.EntityID](fixtures.AutomationRunOrderSeriesBID): "B",
	}, keys)
}
