package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// forktonReader is the reader of Forkton's reports at the instant the fixtures count from, so the
// age of an Enrollment is known to the hour.
func forktonReader(t *testing.T) *externalapi.Client {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ForktonID, apitokens.ScopeAutomationsRead))
}

// A Split's paths are compared with the first on the goal rate on /api as on /ui (ADR 0192): 25 of
// the control's 110 bought within the window and 60 of the variant's, which is significantly better,
// and 26 of the third path's is not. Read at 5% over the two comparisons.
func TestTheAutomationReportComparesASplitsPathsOnTheGoalRate(t *testing.T) {
	c := forktonReader(t)
	params := externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationForktonHoldoutsID)}

	report, err := c.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	compared := lo.FlatMap(report.Splits, func(s externalapi.AutomationSplitFigures, _ int) []externalapi.PathComparison { return s.Comparisons })
	paths := lo.Map(compared, func(c externalapi.PathComparison, _ int) externalapi.StepID { return c.Path.PathID })
	variant := externalapi.StepID(automationstep.MustParseID("7a1c3e5f-2b4d-4f60-8a1b-0000000000b2"))
	third := externalapi.StepID(automationstep.MustParseID("7a1c3e5f-2b4d-4f60-8a1b-0000000000b3"))
	require.Equal(t, []externalapi.StepID{variant, third}, paths)
	assert.Equal(t, int32(7), report.Splits[0].ConversionWindowDays)
	better, same := compared[0], compared[1]
	assert.Equal(t, externalapi.ComparedFigureGoalRate, better.Figure)
	assert.Equal(t, externalapi.ComparisonStatusSignificant, better.Status)
	assert.Equal(t, externalapi.NewOptComparisonDirection(externalapi.ComparisonDirectionBetter), better.Direction)
	assert.Equal(t, int32(25), better.Control.Successes)
	assert.Equal(t, int32(60), better.Path.Successes)
	assert.Equal(t, int32(110), better.Control.Count)
	assert.InDelta(t, 0.3182, better.Difference, 1e-4)
	assert.InDelta(t, 0.0611, better.Lower.Value, 1e-4)
	assert.InDelta(t, 0.5753, better.Upper.Value, 1e-4)
	assert.Equal(t, externalapi.ComparisonStatusNotSignificant, same.Status)
}

// A version the Automation never published is not found.
func TestTheAutomationReportOfAVersionNeverPublishedIsNotFound(t *testing.T) {
	c := forktonReader(t)
	params := externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationForktonHoldoutsID), Version: externalapi.NewOptInt32(99)}

	_, err := c.AutomationsReport(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
