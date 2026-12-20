package mcpserver_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Branch and its otherwise path of the fixture Forking Automation (fixtures/automation_versions.yml).
// forkID reads an id of the fixture Forking Automation.
func forkID(s string) (id automationstep.ID) {
	if err := id.UnmarshalText([]byte(s)); err != nil {
		panic(err)
	}
	return id
}

var (
	forkBranchStep    = forkID("94720000-0000-4000-8000-000000000010")
	forkOtherwisePath = forkID("94720000-0000-4000-8000-000000000012")
)

// An agent reads each fork path's Enrollments and goals in the report (ADR 0124): Bob has no Tag,
// so he takes the Branch's otherwise.
func TestMCPReportGivesEachForkPath(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.ForkingID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationForkingID)})

	require.False(t, res.IsError, res.Text)
	paths := decode(t, res.Text)["paths"]
	assert.Equal(t, []any{map[string]any{
		"stepId": forkBranchStep.String(), "pathId": forkOtherwisePath.String(), "enrollments": float64(1), "goalReached": float64(0),
	}}, paths)
}
