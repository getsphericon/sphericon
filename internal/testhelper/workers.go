package testhelper

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// StartBroadcastWorkers runs a river runtime over a committed env working the Broadcasts' queue with the
// number of workers production gives it until the test ends: for a test of
// what the jobs do to each other's workers, which PerformEnqueuedJobs, one job at a time, cannot
// show.
func (env *TestEnv) StartBroadcastWorkers(t *testing.T) {
	t.Helper()
	require.True(t, env.committed, "testhelper: a river runtime needs a Committed env")
	cfg := jobs.WorkerConfig(Module[*workspaces.Module](env), jobs.NewOrderReactions(env.DB, env.Bus))
	cfg.Queues = map[string]river.QueueConfig{broadcasts.Queue: jobs.Queues()[broadcasts.Queue]}
	delivery := Module[*broadcasts.Delivery](env)
	workers := river.NewWorkers()
	river.AddWorker(workers, jobs.NewSendBroadcastWorker(env.Unscoped, delivery))
	river.AddWorker(workers, jobs.NewSendRecipientWorker(env.Unscoped, delivery))
	cfg.Workers = workers
	runtime, err := river.NewClient(riverdatabasesql.New(env.SQLDB), cfg)
	require.NoError(t, err)
	err = runtime.Start(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, runtime.StopAndCancel(context.WithoutCancel(t.Context()))) })
}
