package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Analytics store's removals are kept 30 days (ADR 0347): the fixtures hold one a day past it and
// one a day inside it.
func TestPruneAnalyticsRemovalsDeletesTheOnesOlderThanThirtyDays(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	env.EnqueueJob(t, jobs.PruneAnalyticsRemovalsArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneAnalyticsRemovalsArgs{})

	ids := env.Unscoped.AnalyticsRemoval.Query().IDsX(ctx)
	assert.Equal(t, []int64{fixtures.AnalyticsRemovalRetainedID}, ids)
}
