package rules_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// storedOrder records an order of the status for Bea and is the Event her Rules are handed.
func storedOrder(t *testing.T, env *testhelper.TestEnv, action, status string) rules.Event {
	t.Helper()
	// test writes: a Trigger filter runs on the stored Event, which every caller hands to Evaluate
	require.NoError(t, env.Publisher().Publish(t.Context(), &events.CollectedEvent{
		WorkspaceID: fixtures.OrScenariosID, ContactID: fixtures.ContactOrScenariosBeaID, Action: action,
		Properties: map[string]any{"status": status}, OccurredAt: time.Now(),
	}))
	stored, ok := lo.Last(env.StoredEvents(t, action))
	require.True(t, ok)
	return rules.Event{
		RowID: stored.ID, ContactID: *stored.ContactID, Action: stored.Action, SourceID: *stored.SourceID,
		RecordedAt: time.Now(), Properties: stored.Properties,
	}
}

// Fixtures: two Rules share the action rule_filter_shared, one for a paid order and one for a refunded.
func TestEvaluateFiresOnlyTheRulesWhoseTriggerFilterTheEventPasses(t *testing.T) {
	env := testhelper.Setup(t)
	ev := storedOrder(t, env, "rule_filter_shared", "refunded")

	fired, err := testhelper.Module[*rules.Module](env).Evaluate(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), ev)

	require.NoError(t, err)
	ruleIDs := ruleIDsOf(t, env, fired)
	assert.Equal(t, []int64{fixtures.RuleOrScenariosFilteredRefundedID}, ruleIDs)
}

func TestEvaluateRunsTheSameQueriesForOneTriggerFilterAndSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.OrScenariosID)
	m := testhelper.Module[*rules.Module](env)
	alone := storedOrder(t, env, "rule_filter_alone", "failed")
	shared := storedOrder(t, env, "rule_filter_shared", "failed")
	n := testhelper.CountQueries(env)

	firedAlone, err := m.Evaluate(t.Context(), s, alone)
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	firedShared, err := m.Evaluate(t.Context(), s, shared)
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Empty(t, firedAlone)
	assert.Empty(t, firedShared)
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
