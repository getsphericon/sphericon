package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: the matches of Hushed's Segment-only Automation came through the two inputs of its Segment
// Event source, and the Events behind AutomationHushedQuiet name no input.
func TestTheInputsBehindQuietTriggersAreReadInTheSameQueriesForOneTriggerAndSeveral(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	s := scoped.New(env.DB, fixtures.HushedID)
	m := testhelper.Module[*automations.Module](env)
	quiet, err := m.QuietTriggers(t.Context(), s)
	require.NoError(t, err)
	quietIDs := lo.Map(quiet, func(q automations.QuietTrigger, _ int) int64 { return q.Automation.ID })
	require.Equal(t, []int64{fixtures.AutomationHushedQuietID, fixtures.AutomationHushedSegmentOnlyID, fixtures.AutomationHushedMixedID}, quietIDs)
	n := testhelper.CountQueries(env)

	_, err = m.TriggerEventSourceInputs(t.Context(), s, quiet[:1])
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	inputs, err := m.TriggerEventSourceInputs(t.Context(), s, quiet)
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Equal(t, []int64{fixtures.EventSourceHushedSegmentDefaultID, fixtures.EventSourceHushedSegmentServerID}, inputs[fixtures.AutomationHushedSegmentOnlyID])
	assert.NotContains(t, inputs, int64(fixtures.AutomationHushedQuietID))
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
