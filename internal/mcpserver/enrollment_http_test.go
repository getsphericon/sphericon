package mcpserver_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads the response an HTTP step kept, under its name, its body wrapped as untrusted (ADR
// 0161): the hook's owner wrote it.
func TestMCPEnrollmentsMarkTheKeptResponseUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	// Eli's Enrollment in AutomationEnrollingCouponInjected stands on the wait after its HTTP step, which
	// kept the hook's answer {"note": injection} (fixtures).
	runID := int64(fixtures.AutomationRunEnrollingCouponInjectedID)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeEnrollmentsRead))

	res := call(t, session, "enrollments_get", map[string]any{"automationId": testhelper.ID(fixtures.AutomationEnrollingCouponInjectedID), "enrollmentId": testhelper.ID(runID)})

	require.False(t, res.IsError, res.Text)
	enrollment := decode(t, res.Text)
	assert.Equal(t, []any{map[string]any{
		"name":   "coupon",
		"status": float64(http.StatusOK),
		"body":   map[string]any{"untrusted_data": map[string]any{"note": injection}},
	}}, enrollment["http"])
}
