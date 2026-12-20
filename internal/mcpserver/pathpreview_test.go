package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMCPPathPreviewUsesAutomationsReadAndWrapsRenderedContent(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead))
	res := call(t, session, "automations_path_preview", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationJobsEmailsThenTagID),
		"contactId":    testhelper.ID(fixtures.ContactUnsubscribedEverythingID),
		"version":      "live",
	})

	require.False(t, res.IsError, res.Text)
	send := object(t, item(t, decode(t, res.Text), "steps", 0), "send")
	assert.Equal(t, "skipped", send["verdict"])
	assert.Equal(t, wrapped("First"), send["subject"])
}

func TestMCPEnrollmentTimelineUsesAutomationsRead(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead))
	res := call(t, session, "enrollments_timeline", map[string]any{
		"automationId": testhelper.ID(fixtures.AutomationWelcomeSeriesID),
		"enrollmentId": testhelper.ID(fixtures.AutomationRunWelcomeWaitingID),
	})

	require.False(t, res.IsError, res.Text)
	step := item(t, decode(t, res.Text), "timeline", 0)
	assert.Equal(t, "wait", step["kind"])
	assert.Contains(t, step, "dueAt")
}
