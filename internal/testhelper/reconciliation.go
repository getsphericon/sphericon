package testhelper

import (
	"testing"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// ReconcileStreams is the periodic sweep and every reconciliation it finds due, with the jobs of
// after their records queue.
func (env *TestEnv) ReconcileStreams(t *testing.T, after ...river.JobArgs) {
	t.Helper()
	only := append([]river.JobArgs{jobs.QueueStreamReconciliationArgs{}, connections.StreamReadArgs{}}, after...)
	env.EnqueueJob(t, jobs.SweepStreamReconciliationsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepStreamReconciliationsArgs{})
	env.PerformEnqueuedJobs(t, only...)
	env.RunScheduledJobs(t, jobs.QueueStreamReconciliationArgs{})
	env.PerformEnqueuedJobs(t, only...)
}
