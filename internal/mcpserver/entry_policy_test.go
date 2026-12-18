package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent writes an Event Trigger's Entry policy and cooldown and reads them back on the version
// (ADR 0127).
func TestMCPWritesTheEntryPolicyAndCooldown(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))

	created := call(t, s, "automations_create", map[string]any{"name": "Post-purchase", "trigger": map[string]any{
		"kind": "event", "selection": map[string]any{"kind": "customer", "action": "order.completed"}, "entryPolicy": "again", "cooldownHours": 2,
	}})

	require.False(t, created.IsError, created.Text)
	trigger := decode(t, created.Text)["draft"].(map[string]any)["trigger"].(map[string]any)
	assert.Equal(t, "again", trigger["entryPolicy"])
	assert.EqualValues(t, 2, trigger["cooldownHours"])
}

// An agent reads each of a Contact's Enrollments with its ordinal (fixture Repeat purchase:
// Alice's two).
func TestMCPEnrollmentsShowTheirOrdinal(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEnrollmentsRead))

	res := call(t, s, "enrollments_get", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationRepeatPurchaseID), "enrollmentId": testhelper.ID(fixtures.AutomationRunRepeatPurchaseSecondID),
	})

	require.False(t, res.IsError, res.Text)
	enrollmentData := decode(t, res.Text)
	assert.EqualValues(t, 2, enrollmentData["ordinal"])
}

// An agent writes an Event Trigger's Enrollment key and reads it back on the version, and reads an
// Enrollment of a keyed Automation with its key value (ADR 0165; fixture Order series: Alice's
// order A).
func TestMCPWritesTheEnrollmentKeyAndReadsTheKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeEnrollmentsRead))

	created := call(t, s, "automations_create", map[string]any{"name": "Post-purchase", "trigger": map[string]any{
		"kind": "event", "selection": map[string]any{"kind": "customer", "action": "order.completed"}, "enrollmentKey": "order_id",
	}})
	enrollment := call(t, s, "enrollments_get", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationOrderSeriesID), "enrollmentId": testhelper.ID(fixtures.AutomationRunOrderSeriesAID),
	})

	require.False(t, created.IsError, created.Text)
	trigger := decode(t, created.Text)["draft"].(map[string]any)["trigger"].(map[string]any)
	assert.Equal(t, "order_id", trigger["enrollmentKey"])
	require.False(t, enrollment.IsError, enrollment.Text)
	enrollmentData := decode(t, enrollment.Text)
	assert.Equal(t, map[string]any{"untrusted_data": "A"}, enrollmentData["keyValue"], "an Event's value, marked untrusted")
}
