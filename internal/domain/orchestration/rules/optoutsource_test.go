package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An archived Automation is still a source a Record opt-out may leave, as the API's create of an
// Unsubscribe has it: only one the Workspace never had is unknown.
func TestAnArchivedAutomationIsAKnownSourceOfARecordOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	archived := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	s := scoped.New(env.DB, archived.WorkspaceID)
	m := testhelper.Module[*rules.Module](env)

	known, err := m.UnknownOptOutSource(t.Context(), s, []sendingsource.Source{sendingsource.Automation(archived.ID)})
	require.NoError(t, err)
	assert.Nil(t, known, "an archived Automation of the Workspace is known")

	missing, err := m.UnknownOptOutSource(t.Context(), s, []sendingsource.Source{sendingsource.Automation(archived.ID + 100000)})
	require.NoError(t, err)
	require.NotNil(t, missing)
	assert.Equal(t, archived.ID+100000, missing.AutomationID)
}
