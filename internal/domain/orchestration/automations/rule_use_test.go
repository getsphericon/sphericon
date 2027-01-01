package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation an active Rule enrolls Contacts in is not archived: the refusal names the Rule
// (ADR 0099, ADR 0100). A Rule made inactive no longer holds it: its Publish refuses an archived
// Automation.
func TestAnAutomationAnActiveRuleEnrollsInIsNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	named := []liveuse.User{{Kind: liveuse.Rule, ID: fixtures.RuleEnrollWaitFirstID, Name: fixtures.RuleEnrollWaitFirstName}}

	_, err := m.Archive(ctx, s, fixtures.AutomationJobsWaitFirstID)
	refused, ok := liveuse.As(err)
	require.True(t, ok)
	assert.Equal(t, named, refused.Users)
	kept, err := m.Get(ctx, s, fixtures.AutomationJobsWaitFirstID)
	require.NoError(t, err)
	assert.Nil(t, kept.ArchivedAt)

	// test writes: the deactivation is the operation under test: the test asserts the Automation the Rule enrolls in can be archived once the Rule is inactive
	_, err = testhelper.Module[*rules.Module](env).Deactivate(ctx, s, fixtures.RuleEnrollWaitFirstID)
	require.NoError(t, err)
	archived, err := m.Archive(ctx, s, fixtures.AutomationJobsWaitFirstID)
	require.NoError(t, err, "an inactive Rule holds nothing")
	assert.NotNil(t, archived.ArchivedAt)
}
