package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
)

// A run with no Step record that keeps something keeps nothing, and reads no Step of its version.
func TestARunWithoutKeepingRecordsKeepsNothing(t *testing.T) {
	run := &ent.AutomationRun{Edges: ent.AutomationRunEdges{Version: &ent.AutomationVersion{}}}

	assert.Empty(t, automations.KeptEvents(run))
	assert.Empty(t, automations.KeptResponses(run))
}
