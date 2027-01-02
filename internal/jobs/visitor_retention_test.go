package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The daily tick runs the deletion of every live Workspace, each by its own period (ADR 0215); the erase of Doomed, a
// deleted one, takes all of it.
func TestTheDailyTickDeletesTheUnidentifiedVisitorsOfEachLiveWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.VisitorRetentionArgs{})
	env.PerformEnqueuedJobs(t, jobs.VisitorRetentionArgs{})
	tries := env.JobsOf(t, jobs.WorkspaceVisitorRetentionArgs{}.Kind())
	queued := lo.Map(tries, func(args map[string]any, _ int) any { return args["workspaceId"] })

	env.PerformEnqueuedJobs(t, jobs.WorkspaceVisitorRetentionArgs{})

	assert.Contains(t, queued, float64(fixtures.PasserbyID))
	assert.NotContains(t, queued, float64(fixtures.DoomedID))
	left := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceIDIn(fixtures.PasserbyID, fixtures.DrifterID)).IDsX(t.Context())
	assert.ElementsMatch(t, []int64{
		fixtures.VisitorPasserbyRegularID, fixtures.VisitorPasserbyReaderID, fixtures.VisitorDrifterFreshID,
	}, left)
}
