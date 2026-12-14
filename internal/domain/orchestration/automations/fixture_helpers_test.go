package automations_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// liveVersionOf is the live version of the fixture Automation: the Trigger action and the Steps a
// test reads from the fixture, not from a copy of them written into the test.
func liveVersionOf(t *testing.T, env *testhelper.TestEnv, automationID int64) *ent.AutomationVersion {
	t.Helper()
	a, err := env.Unscoped.Automation.Query().Where(automation.ID(automationID)).WithLiveVersion().Only(t.Context())
	require.NoError(t, err)
	version := a.LiveVersion()
	require.NotNil(t, version, "the fixture Automation is live")
	return version
}

// standingOn is the fixture Enrollment runID, which stands on a Step with a record still open, and
// that record, with the env's clock moved to the moment the Enrollment reached the Step: the moment
// its deadline and its window count from, so a test moves the clock from where the fixture put it,
// not from the time the package happened to load the fixtures.
func standingOn(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, runID int64) (*ent.AutomationRun, *ent.AutomationStepRecord) {
	t.Helper()
	run, err := env.Unscoped.AutomationRun.Get(t.Context(), runID)
	require.NoError(t, err)
	require.NotNil(t, run.CurrentStepID, "the fixture Enrollment stands on a Step")
	record, err := env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(*run.CurrentStepID), automationsteprecord.LeftAtIsNil()).
		Only(t.Context())
	require.NoError(t, err, "the fixture Enrollment holds one open record of its Step")
	clock.Set(record.ReachedAt)
	return run, record
}

// queueStepOf puts the job of the Step the fixture Enrollment stands on in the queue, as the arrival of
// the Event its Wait for event left on `arrived` would have queued it.
func queueStepOf(t *testing.T, env *testhelper.TestEnv, run *ent.AutomationRun, record *ent.AutomationStepRecord) {
	t.Helper()
	// test writes: the queued job is the one the arrival at the Step queued: no fixture holds a job in the queue
	env.EnqueueJob(t, automations.RunStepArgs{WorkspaceID: run.WorkspaceID, RunID: run.ID, StepID: record.StepID})
}

// queueTimeout puts the job of the Wait for event the fixture Enrollment stands on in the queue,
// due at the record's deadline, as the job its arrival at the Step queued would wait.
func queueTimeout(t *testing.T, env *testhelper.TestEnv, run *ent.AutomationRun, record *ent.AutomationStepRecord) {
	t.Helper()
	require.NotNil(t, record.DueAt, "the Wait for event's record holds its deadline")
	// test writes: the queued job is the timeout the Enrollment's arrival at the Wait would have queued: no fixture holds a job in the queue
	env.EnqueueScheduledJob(t, automations.RunStepArgs{WorkspaceID: run.WorkspaceID, RunID: run.ID, StepID: record.StepID}, *record.DueAt)
}
