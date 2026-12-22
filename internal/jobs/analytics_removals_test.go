package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Analytics store's removals are kept 30 days (ADR 0347).
func TestPruneAnalyticsRemovalsDeletesTheOnesOlderThanThirtyDays(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: removals of different ages, the subject of the prune
	env.Unscoped.AnalyticsRemoval.Create().SetWorkspaceID(fixtures.AcmeID).SetCreatedAt(time.Now().Add(-31 * 24 * time.Hour)).ExecX(ctx)
	// test writes: a removal inside its retention, which the prune keeps
	recent := env.Unscoped.AnalyticsRemoval.Create().SetWorkspaceID(fixtures.AcmeID).SetCreatedAt(time.Now().Add(-29 * 24 * time.Hour)).SaveX(ctx)
	w := jobs.NewPruneWorker[jobs.PruneAnalyticsRemovalsArgs](jobs.Deps{AnalyticsStore: testhelper.Module[*analyticsstore.Module](env), Unscoped: env.Unscoped})

	require.NoError(t, w.Work(ctx, job(jobs.PruneAnalyticsRemovalsArgs{})))

	ids := env.Unscoped.AnalyticsRemoval.Query().IDsX(ctx)
	assert.Equal(t, []int64{recent.ID}, ids)
}
