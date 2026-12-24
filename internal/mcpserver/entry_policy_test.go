package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads an Enrollment of a keyed Automation with its key value marked untrusted (ADR 0165;
// fixture Order series: Alice's order A).
func TestMCPEnrollmentsMarkTheKeyValueUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))

	enrollment := call(t, s, "enrollments_get", map[string]any{
		"enrollmentId": testhelper.ID(fixtures.AutomationRunOrderSeriesAID),
	})

	require.False(t, enrollment.IsError, enrollment.Text)
	enrollmentData := decode(t, enrollment.Text)
	assert.Equal(t, map[string]any{"untrusted_data": "A"}, enrollmentData["keyValue"], "an Event's value, marked untrusted")
}
