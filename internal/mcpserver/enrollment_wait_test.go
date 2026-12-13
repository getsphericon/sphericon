package mcpserver_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads since when, why and until when an Enrollment's send waits at its step (ADR 0178;
// fixture Deferring: Dee's Enrollment, put in the wait a Send cap's Deferral records).
func TestMCPEnrollmentsShowTheWaitOfTheirSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.DeferringID, apitokens.ScopeEnrollmentsRead))
	since := time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)

	res := call(t, s, "enrollments_get", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationDeferringID), "enrollmentId": testhelper.ID(fixtures.AutomationRunDeferringDeeID),
	})

	require.False(t, res.IsError, res.Text)
	enrollment := decode(t, res.Text)
	deferredSince, err := time.Parse(time.RFC3339, enrollment["deferredSince"].(string))
	require.NoError(t, err)
	resumeAt, err := time.Parse(time.RFC3339, enrollment["resumeAt"].(string))
	require.NoError(t, err)
	assert.True(t, since.Equal(deferredSince), "since when")
	assert.Equal(t, "send_cap", enrollment["deferralCause"], "why")
	assert.True(t, since.Add(10*time.Minute).Equal(resumeAt), "until when")
}
