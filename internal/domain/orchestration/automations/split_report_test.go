package automations_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The Split of these tests: a control, a variant and a second variant, with a Conversion window of
// 7 days, and the goal of the Automation, a purchase.
var (
	reportSplitID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-0000000000a1")
	controlPathID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-0000000000b1")
	variantPathID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-0000000000b2")
	thirdPathID   = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-0000000000b3")
	sendStepID    = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-0000000000c1")
)

const (
	purchased = "purchased"
	day       = 24 * time.Hour
)

// splitWorld is an Automation whose live version holds the Split above, read on a clock the test
// sets.
type splitWorld struct {
	env    *testhelper.TestEnv
	module *automations.Module
	clock  *testhelper.Clock
	id     int64
	next   int
}

// newSplitWorld publishes an Automation with the Split of the given paths (the first is the
// control, each of weight 100/n is not needed: the draw is not under test) and, when goal is set,
// the purchase as its goal. The clock stands on the Instance's fixtures moment.
func newSplitWorld(t *testing.T, goal bool, paths ...automationstep.ID) *splitWorld {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	w := &splitWorld{env: env, module: testhelper.Module[*automations.Module](env), clock: clock}
	w.id = w.publish(t, goal, paths...)
	return w
}

// republish publishes the Automation again with the Split unchanged: a new version.
func (w *splitWorld) republish(t *testing.T) {
	t.Helper()
	s := w.env.DB.Scoped(fixtures.AcmeID)
	steps := splitSteps(controlPathID, variantPathID)
	// test writes: the edit and the Publish that make the second version, the Split as it was
	_, err := w.module.Update(t.Context(), s, w.id, automations.UpdateInput{Steps: &steps})
	require.NoError(t, err)
	_, err = w.module.Publish(t.Context(), s, w.id, testhelper.AutomationRevisionIn(t.Context(), t, s, w.id))
	require.NoError(t, err)
}

// splitSteps is the root path holding the Split of the paths, an empty path each.
func splitSteps(paths ...automationstep.ID) automationstep.Path {
	splitPaths := make([]automationstep.SplitPath, len(paths))
	for i, id := range paths {
		splitPaths[i] = automationstep.SplitPath{ID: id, Weight: 100 / len(paths), Steps: []automationstep.Step{}}
	}
	splitPaths[0].Weight += 100 - (100/len(paths))*len(paths)
	return automationstep.Root(automationstep.Step{ID: reportSplitID, Payload: automationstep.Split{ConversionWindowDays: 7, Paths: splitPaths}})
}

// publish creates the Automation and publishes its first version, returning the Automation's id.
func (w *splitWorld) publish(t *testing.T, goal bool, paths ...automationstep.ID) int64 {
	t.Helper()
	s := w.env.DB.Scoped(fixtures.AcmeID)
	steps := splitSteps(paths...)
	in := automations.CreateInput{Name: "Split", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signed_up"}}, Steps: &steps}
	if goal {
		in.GoalEvent = &eventmatcher.Matcher{Action: purchased}
	}
	// test writes: the Automation under report, published with the Split and the goal the report reads
	a, err := w.module.Create(t.Context(), s, in)
	require.NoError(t, err)
	_, err = w.module.Publish(t.Context(), s, a.ID, testhelper.AutomationRevisionIn(t.Context(), t, s, a.ID))
	require.NoError(t, err)
	return a.ID
}

// enrollment is one Enrollment of the Split's version that took path and left the Split leftAgo
// before the clock's now.
type enrollment struct {
	path    automationstep.ID
	leftAgo time.Duration
	state   automationrun.ProgressState
	// goalAfter is when the Contact recorded the goal Event, after leaving the Split; nil is never.
	goalAfter *time.Duration
	// imported makes that Event loaded history.
	imported bool
	// skippedSend adds a send Step the Enrollment skipped after the Split.
	skippedSend bool
}

// after is a pointer to d, for an enrollment's goalAfter.
func after(d time.Duration) *time.Duration { return &d }

// enroll writes each enrollment of the live version: a Contact, its Enrollment, the Split's record
// and, when it has one, the goal Event.
func (w *splitWorld) enroll(t *testing.T, version *ent.AutomationVersion, es ...enrollment) {
	t.Helper()
	ctx := t.Context()
	now := w.clock.Now()
	for _, e := range es {
		w.next++
		// test writes: the Enrollments and their records are the data the report counts; running a hundred of them through the engine would test the engine
		var c *ent.Contact
		require.NoError(t, w.env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			var err error
			c, err = testhelper.UnscopedOf(tx).Contact.Create().SetSource(contact.SourceManual).SetWorkspaceID(fixtures.AcmeID).
				SetEmail(emailaddress.Address(fmt.Sprintf("split-%d@example.com", w.next))).Save(ctx)
			return err
		}))
		left := now.Add(-e.leftAgo)
		run := w.env.Unscoped.AutomationRun.Create().SetWorkspaceID(fixtures.AcmeID).SetAutomationID(version.AutomationID).
			SetContactID(c.ID).SetVersionID(version.ID).SetOrdinal(1).SetProgressState(e.state).
			SetBeganAt(left.Add(-time.Hour)).SaveX(ctx)
		w.env.Unscoped.AutomationStepRecord.Create().SetWorkspaceID(fixtures.AcmeID).SetRunID(run.ID).SetStepID(reportSplitID).
			SetReachedAt(left.Add(-time.Minute)).SetLeftAt(left).SetOutcome(automationsteprecord.OutcomePath).SetPathID(e.path).ExecX(ctx)
		if e.skippedSend {
			w.env.Unscoped.AutomationStepRecord.Create().SetWorkspaceID(fixtures.AcmeID).SetRunID(run.ID).SetStepID(sendStepID).
				SetReachedAt(left).SetLeftAt(left.Add(time.Minute)).SetOutcome(automationsteprecord.OutcomeSkipped).SetSkipReason(skipreason.Suppressed).ExecX(ctx)
		}
		if e.goalAfter != nil {
			cause := events.Cause{}
			if e.imported {
				cause = events.Backfill()
			}
			require.NoError(t, w.env.Publisher().Publish(events.WithCause(ctx, cause), &events.CollectedEvent{
				WorkspaceID: fixtures.AcmeID, ContactID: c.ID, Action: purchased, OccurredAt: left.Add(*e.goalAfter),
			}))
		}
	}
}

// times is n copies of e.
func times(n int, e enrollment) []enrollment {
	out := make([]enrollment, n)
	for i := range out {
		out[i] = e
	}
	return out
}

// report is the Automation's Split figures read at the clock's now: the live version by default.
func (w *splitWorld) report(t *testing.T) []automations.SplitFigures {
	t.Helper()
	got, err := w.module.ReportOf(t.Context(), w.env.DB.Scoped(fixtures.AcmeID), w.id, automations.ReportPeriod30Days, automations.LiveVersion)
	require.NoError(t, err)
	return got.Splits
}

func (w *splitWorld) liveVersion(t *testing.T) *ent.AutomationVersion {
	t.Helper()
	return liveVersionOf(t, w.env, w.id)
}

func splitPathOf(figures automations.SplitFigures, id automationstep.ID) automations.SplitPathFigures {
	for _, p := range figures.Paths {
		if p.PathID == id {
			return p
		}
	}
	return automations.SplitPathFigures{}
}

// Only an Enrollment that left the Split at least the window ago is counted; it is converted when
// its Contact recorded the goal Event within the window after leaving, whatever the Enrollment did
// afterwards, and the send it skipped keeps it on its path. A goal Event after the window, a loaded
// one and none do not convert.
func TestASplitPathCountsEnrollmentsPastTheWindowAndTheirConversionsWithinIt(t *testing.T) {
	w := newSplitWorld(t, true, controlPathID, variantPathID)
	w.enroll(t, w.liveVersion(t), []enrollment{
		// the control
		{path: controlPathID, leftAgo: 10 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day)},
		{path: controlPathID, leftAgo: 10 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(8 * day)},
		{path: controlPathID, leftAgo: 10 * day, state: automationrun.ProgressStateCompleted},
		{path: controlPathID, leftAgo: 3 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day)},
		{path: controlPathID, leftAgo: 6*day + 23*time.Hour, state: automationrun.ProgressStateActive},
		// the variant
		{path: variantPathID, leftAgo: 7 * day, state: automationrun.ProgressStateExited, goalAfter: after(time.Hour)},
		{path: variantPathID, leftAgo: 9 * day, state: automationrun.ProgressStateActive, goalAfter: after(6 * day), skippedSend: true},
		{path: variantPathID, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day), imported: true},
	}...)

	got := w.report(t)

	require.NotEmpty(t, got)
	control, variant := splitPathOf(got[0], controlPathID), splitPathOf(got[0], variantPathID)
	assert.Equal(t, automations.SplitPathFigures{PathID: controlPathID, Enrollments: 5, Counted: 3, Conversions: new(1)}, control)
	assert.Equal(t, automations.SplitPathFigures{PathID: variantPathID, Enrollments: 3, Counted: 3, Conversions: new(2)}, variant,
		"an exit and a skipped send keep the Enrollment; a loaded goal Event does not convert")
	assert.Equal(t, 7, got[0].ConversionWindowDays)
	assert.Equal(t, reportSplitID, got[0].StepID)
}

// Below 100 counted Enrollments or 10 conversions on a side the comparison is collecting, with its
// estimate; a strong effect past both is significant and better; none is not significant.
func TestASplitPathIsComparedWithTheControlOnTheGoalRate(t *testing.T) {
	w := newSplitWorld(t, true, controlPathID, variantPathID, thirdPathID)
	v := w.liveVersion(t)
	converted := func(path automationstep.ID, n, ofWhich int) {
		w.enroll(t, v, times(ofWhich, enrollment{path: path, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day)})...)
		w.enroll(t, v, times(n-ofWhich, enrollment{path: path, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted})...)
	}
	converted(controlPathID, 400, 40)
	converted(variantPathID, 400, 120)
	converted(thirdPathID, 400, 41)

	got := w.report(t)

	require.NotEmpty(t, got)
	versus := got[0].Comparisons
	statuses := lo.Map(versus, func(c automations.PathComparison, _ int) statistics.Status { return c.Status })
	require.Equal(t, []statistics.Status{statistics.Significant, statistics.NotSignificant}, statuses)
	control, variant, third := statistics.Proportion(400, 40), statistics.Proportion(400, 120), statistics.Proportion(400, 41)
	min := statistics.Minimum{Samples: 100, Successes: 10}
	wantVariant := statistics.Compare(control, variant, statistics.Options{Comparisons: 2, Minimum: min})
	assert.Equal(t, automations.PathComparison{
		Figure:     automations.GoalRate,
		Control:    automations.ComparedPath{PathID: controlPathID, Count: 400, Successes: 40, Value: 0.1},
		Path:       automations.ComparedPath{PathID: variantPathID, Count: 400, Successes: 120, Value: 0.3},
		Difference: wantVariant.Difference, Lower: &wantVariant.Lower, Upper: &wantVariant.Upper,
		Status: statistics.Significant, Direction: statistics.Better,
	}, versus[0], "a strong effect is significant and better, read at 2.5% of three paths")
	wantThird := statistics.Compare(control, third, statistics.Options{Comparisons: 2, Minimum: min})
	assert.Equal(t, &wantThird.Lower, versus[1].Lower)
}

func TestAComparisonBelowTheMinimumIsCollecting(t *testing.T) {
	w := newSplitWorld(t, true, controlPathID, variantPathID)
	v := w.liveVersion(t)
	w.enroll(t, v, times(99, enrollment{path: controlPathID, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day)})...)
	w.enroll(t, v, times(150, enrollment{path: variantPathID, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted})...)

	got := w.report(t)

	require.NotEmpty(t, got)
	require.NotEmpty(t, got[0].Comparisons)
	assert.Equal(t, statistics.Collecting, got[0].Comparisons[0].Status)
	assert.Equal(t, statistics.NoDirection, got[0].Comparisons[0].Direction)
}

// An Automation with no goal lists the goal rate absent, with its reason, and compares nothing.
func TestASplitOfAnAutomationWithNoGoalHasNoGoalRate(t *testing.T) {
	w := newSplitWorld(t, false, controlPathID, variantPathID)
	w.enroll(t, w.liveVersion(t), enrollment{path: controlPathID, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted})

	got := w.report(t)

	require.NotEmpty(t, got)
	assert.Equal(t, []automations.AbsentFigure{{Figure: automations.GoalRate, Reason: automations.NoGoal}}, got[0].Absent)
	assert.Empty(t, got[0].Comparisons)
	assert.Nil(t, splitPathOf(got[0], controlPathID).Conversions)
}

// The live version is read by default, an earlier one on request, and a newly published version
// starts at zero; a version the Automation never had is not found.
func TestTheSplitIsReadPerVersion(t *testing.T) {
	w := newSplitWorld(t, true, controlPathID, variantPathID)
	first := w.liveVersion(t)
	w.enroll(t, first, enrollment{path: controlPathID, leftAgo: 9 * day, state: automationrun.ProgressStateCompleted, goalAfter: after(day)})
	w.republish(t)

	live := w.report(t)
	earlier, err := w.module.ReportOf(t.Context(), w.env.DB.Scoped(fixtures.AcmeID), w.id, automations.ReportPeriod30Days, first.Version)
	require.NoError(t, err)
	_, unknown := w.module.ReportOf(t.Context(), w.env.DB.Scoped(fixtures.AcmeID), w.id, automations.ReportPeriod30Days, 99)

	require.NotEmpty(t, live)
	require.NotEmpty(t, earlier.Splits)
	assert.Equal(t, first.Version+1, live[0].Version)
	assert.Equal(t, automations.SplitPathFigures{PathID: controlPathID, Conversions: new(0)}, splitPathOf(live[0], controlPathID))
	assert.Equal(t, first.Version, earlier.Splits[0].Version)
	assert.Equal(t, 1, splitPathOf(earlier.Splits[0], controlPathID).Enrollments)
	assert.ErrorIs(t, unknown, automations.ErrVersionNotFound)
}
