package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The Split reports (ADR 0192) are read from the Automations of Forkton, each of which holds a Split in
// one state its report tells apart. An Enrollment of theirs left the Split eight days ago, past its
// Conversion window of seven days, unless a test says another time. Which path a Contact takes is the
// hash's (automationstep.Draw), and the report reads the path the Enrollment kept, so the rows name it.

// The Steps of every Split of Forkton: itself, and its paths, the control first.
var (
	forkSplitID = forkStep("7a1c3e5f-2b4d-4f60-8a1b-0000000000a1")
	forkControl = forkStep("7a1c3e5f-2b4d-4f60-8a1b-0000000000b1")
	forkVariant = forkStep("7a1c3e5f-2b4d-4f60-8a1b-0000000000b2")
	forkThird   = forkStep("7a1c3e5f-2b4d-4f60-8a1b-0000000000b3")
)

func forkStep(id string) siteapi.StepID { return siteapi.StepID(automationstep.MustParseID(id)) }

// forkEnv is an environment whose clock reads the instant the fixtures count from, so the age of an
// Enrollment is known to the hour.
func forkEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	return env
}

// forkSplit is the Split of the report, the only one of its Automation.
func forkSplit(t *testing.T, report *siteapi.AutomationReport) siteapi.AutomationSplitFigures {
	t.Helper()
	splits := lo.Map(report.Splits, func(s siteapi.AutomationSplitFigures, _ int) siteapi.StepID { return s.StepID })
	require.Equal(t, []siteapi.StepID{forkSplitID}, splits)
	return report.Splits[0]
}

// forkResultOf is the Result of the Split with the name, and the paths it compares with the control.
func forkResultOf(t *testing.T, split siteapi.AutomationSplitFigures, name string) (result siteapi.AutomationSplitWorkspaceResult, compared []siteapi.StepID) {
	t.Helper()
	result, found := lo.Find(split.WorkspaceResults, func(r siteapi.AutomationSplitWorkspaceResult) bool { return string(r.Name) == name })
	require.True(t, found, name)
	compared = lo.Map(result.Comparisons, func(c siteapi.WorkspaceResultComparison, _ int) siteapi.StepID { return c.Path.PathID })
	return result, compared
}

// forkFigures are the figures the Split's paths are compared on, in their order.
func forkFigures(split siteapi.AutomationSplitFigures) []siteapi.ComparedFigure {
	return lo.Map(split.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.ComparedFigure { return c.Figure })
}

// forkResult is the count of a Result on a path.
func forkResult(path siteapi.StepID, conversions int32) siteapi.AutomationSplitResultPath {
	return siteapi.AutomationSplitResultPath{PathID: path, Conversions: conversions}
}

// forkResults are the counts of each path for each Result of the Split, by the Result's name.
func forkResults(split siteapi.AutomationSplitFigures) map[string][]siteapi.AutomationSplitResultPath {
	return lo.SliceToMap(split.WorkspaceResults, func(r siteapi.AutomationSplitWorkspaceResult) (string, []siteapi.AutomationSplitResultPath) {
		return string(r.Name), r.Paths
	})
}
