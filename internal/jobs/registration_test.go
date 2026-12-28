package jobs_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/riverqueue/river"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type queuesUnknownArgs struct{}

func (queuesUnknownArgs) Kind() string { return "test_queues_unknown" }

type unknownArgs struct{}

func (unknownArgs) Kind() string { return "test_unknown" }

// queuesUnknownWorker queues a job no worker is registered for, through the river client of the job
// it runs in.
type queuesUnknownWorker struct {
	river.WorkerDefaults[queuesUnknownArgs]
}

func (queuesUnknownWorker) Work(ctx context.Context, _ *river.Job[queuesUnknownArgs]) error {
	_, err := river.ClientFromContext[*sql.Tx](ctx).Insert(ctx, unknownArgs{}, nil)
	return err
}

// A forgotten registration is found where the job is queued from, in a test as in production. The
// worker reaches the test as an Edition's does, through its registrations.
func TestAJobOfAnUnknownKindIsRefusedWhenAJobQueuesIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEditionOverride(func(i do.Injector) {
		do.OverrideValue(i, app.EditionParts{Jobs: []jobextension.Registration{jobextension.OfInstance(queuesUnknownWorker{})}})
	}))
	env.EnqueueJob(t, queuesUnknownArgs{})

	env.TryPerformEnqueuedJobs(t, queuesUnknownArgs{})

	rows := env.JobRowsOf(t, queuesUnknownArgs{}.Kind())
	require.NotEmpty(t, rows)
	require.NotEmpty(t, rows[0].Errors, "the first attempt fails")
	assert.Contains(t, rows[0].Errors[0].Error, "job kind is not registered")
	queued := env.JobRowsOf(t, unknownArgs{}.Kind())
	assert.Empty(t, queued)
}
