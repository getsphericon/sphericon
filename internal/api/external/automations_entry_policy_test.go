package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// againTrigger is an Event Trigger whose Contacts enter again after the cooldown.
func againTrigger(hours int32) externalapi.AutomationTriggerInput {
	return externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(externalapi.EventTriggerInput{
		Kind: externalapi.EventTriggerInputKindEvent, Selection: testhelper.ExternalTrigger("order.completed").OneOf.EventTriggerInput.Selection,
		EntryPolicy:   externalapi.NewOptEntryPolicy(externalapi.EntryPolicyAgain),
		CooldownHours: externalapi.NewOptEntryCooldownHours(externalapi.EntryCooldownHours(hours)),
	})}
}

// An Event Trigger's Entry policy and cooldown in hours round-trip through /api (ADR 0127).
func TestExternalEntryPolicyAndCooldownRoundTrip(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateAutomationInput{Name: "Post-purchase", Trigger: againTrigger(30 * 24)}

	created, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &created.Response.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"again","cooldownHours":720,"enrollmentKey":""}`, stored)
	assertStoredAutomation(t, env, &created.Response, "Post-purchase")
}

// A cooldown under the contract's hour is a 400 (ADR 0127).
func TestExternalEntryCooldownUnderAnHourIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateAutomationInput{Name: "Too often", Trigger: againTrigger(0)}

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, problem.Detail.Value, "cooldown")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Too often")
}

// A Contact's Enrollments in an Automation that enrolled her twice are each listed with their
// ordinal (fixture Repeat purchase: Alice's two).
func TestExternalEnrollmentsAreListedWithTheirOrdinal(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationRepeatPurchaseID)}

	listed, err := c.EnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ordinals := lo.SliceToMap(listed.Items, func(e externalapi.EnrollmentResource) (externalapi.EntityID, int32) { return e.ID, e.Ordinal })
	assert.Equal(t, map[externalapi.EntityID]int32{
		entityIDString(fixtures.AutomationRunRepeatPurchaseFirstID):  1,
		entityIDString(fixtures.AutomationRunRepeatPurchaseSecondID): 2,
	}, ordinals)
}

func TestExternalEnrollmentIsReadWithItsOrdinal(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunRepeatPurchaseSecondID)}

	second, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), second.Ordinal)
	assert.Equal(t, testhelper.EID[externalapi.EntityID](fixtures.ContactAliceID), second.ContactID)
}
