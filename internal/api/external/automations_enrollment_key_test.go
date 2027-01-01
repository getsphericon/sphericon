package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Event Trigger's Enrollment key round-trips through /api (ADR 0165).
func TestExternalEnrollmentKeyRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	trigger := externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(externalapi.EventTriggerInput{
		Kind: externalapi.EventTriggerInputKindEvent, Selection: testhelper.ExternalTrigger("order.completed").OneOf.EventTriggerInput.Selection, EnrollmentKey: externalapi.NewOptString("order_id"),
	})}
	form := &externalapi.CreateAutomationInput{Name: "Post-purchase", Trigger: trigger}

	created, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &created.Response.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":"order_id"}`, stored)
	assertStoredAutomation(t, env, &created.Response, "Post-purchase")
}

// An Enrollment of a keyed Automation is read with its key value (fixture Order series: Alice's
// order B).
func TestExternalEnrollmentIsReadWithItsKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunOrderSeriesBID)}

	enrollment, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptString("B"), enrollment.KeyValue)
}
