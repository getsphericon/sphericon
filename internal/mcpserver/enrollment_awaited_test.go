package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads the Event a Wait for event arrived on, under its name, its action and properties
// wrapped as untrusted (ADR 0136): someone outside the Workspace wrote them. Eli's Enrollment in
// AutomationEnrollingPurchaseArrived stands past the Wait for event `purchase`, which arrived on an
// order.created whose note is `injection` (fixtures).
func TestMCPEnrollmentsMarkTheKeptEventUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeEnrollmentsRead))

	res := call(t, session, "enrollments_get", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationEnrollingPurchaseArrivedID), "enrollmentId": testhelper.ID(fixtures.AutomationRunEnrollingPurchaseArrivedID),
	})

	require.False(t, res.IsError, res.Text)
	enrollment := decode(t, res.Text)
	assert.Equal(t, []any{map[string]any{
		"name":       "purchase",
		"action":     map[string]any{"untrusted_data": "order.created"},
		"properties": map[string]any{"untrusted_data": map[string]any{"note": injection}},
	}}, enrollment["awaited"])
}
