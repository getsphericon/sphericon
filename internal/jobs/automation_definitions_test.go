package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// definitionOf is the root path of the live version of a fixture Automation: its Steps and their
// ids as the fixture stores them, which a test asserts on instead of minting ids of its own.
func definitionOf(t *testing.T, env *testhelper.TestEnv, automationID int64) automationstep.Path {
	t.Helper()
	a, err := env.Unscoped.Automation.Query().Where(automation.ID(automationID)).WithLiveVersion().Only(t.Context())
	require.NoError(t, err)
	version := a.LiveVersion()
	require.NotNil(t, version, "the fixture Automation is live")
	return version.Steps
}

// branchOf is the Branch the step holds.
func branchOf(t *testing.T, step automationstep.Step) automationstep.Branch {
	t.Helper()
	b, ok := step.Payload.(automationstep.Branch)
	require.True(t, ok, "the step is a Branch, not %T", step.Payload)
	return b
}

// splitOf is the Split the step holds.
func splitOf(t *testing.T, step automationstep.Step) automationstep.Split {
	t.Helper()
	s, ok := step.Payload.(automationstep.Split)
	require.True(t, ok, "the step is a Split, not %T", step.Payload)
	return s
}

// waitForEventOf is the Wait for event the step holds.
func waitForEventOf(t *testing.T, step automationstep.Step) automationstep.WaitForEvent {
	t.Helper()
	w, ok := step.Payload.(automationstep.WaitForEvent)
	require.True(t, ok, "the step is a Wait for event, not %T", step.Payload)
	return w
}
