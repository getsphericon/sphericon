package testhelper

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// StartBroadcastWorkers is StartWorkers for the Broadcasts' queue, with the number of workers production
// gives it.
func (env *TestEnv) StartBroadcastWorkers(t *testing.T) (stop func()) {
	t.Helper()
	return env.StartWorkers(t, map[string]river.QueueConfig{broadcasts.Queue: jobs.Queues()[broadcasts.Queue]})
}

// StartWorkers runs a river runtime over a committed env working the queues, each as the test sets it,
// until the test ends: for a test of what the jobs do to each other's workers, which PerformEnqueuedJobs,
// one job at a time, cannot show. stop stops the client as a restart does once its running jobs had their
// time: it cancels them and returns when they have ended.
func (env *TestEnv) StartWorkers(t *testing.T, queues map[string]river.QueueConfig) (stop func()) {
	t.Helper()
	require.True(t, env.committed, "testhelper: a river runtime needs a Committed env")
	cfg := env.workerConfig(t)
	cfg.Queues = queues
	runtime, err := river.NewClient(riverdatabasesql.New(env.SQLDB), cfg)
	require.NoError(t, err)
	err = runtime.Start(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	stop = func() { require.NoError(t, runtime.StopAndCancel(context.WithoutCancel(t.Context()))) }
	t.Cleanup(stop)
	return stop
}
