package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Several slow services can take every worker that reads streams, and no HTTP call of an Automation or
// a Rule may wait for them.
func TestStreamReadsTakeNoWorkerOfTheHTTPCalls(t *testing.T) {
	queue := connections.StreamReadArgs{}.InsertOpts().Queue
	assert.Positive(t, jobs.Queues()[queue].MaxWorkers)
	calls := []string{automations.RunHTTPStepArgs{}.InsertOpts().Queue, rules.HTTPArgs{}.InsertOpts().Queue}
	assert.NotContains(t, calls, queue)
}

func TestAPassOverTheSettingsIsAskedForAgainWhileOneRuns(t *testing.T) {
	env := testhelper.Setup(t)
	client := testhelper.RiverClientOn(t, env.SQLDB)
	queued := jobs.QueueSettingsSweep(t.Context(), client)
	require.True(t, queued)
	again := jobs.QueueSettingsSweep(t.Context(), client)
	assert.False(t, again, "the pass under way may have begun with the manifests before")
	env.PerformEnqueuedJobs(t, jobs.SweepConnectionSettingsArgs{})
	after := jobs.QueueSettingsSweep(t.Context(), client)
	assert.True(t, after)
}
