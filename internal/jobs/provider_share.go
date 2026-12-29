package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// providerShare says of every job which queue's worker it takes, so that one Provider takes no
// more than its share of them (ADR 0351) and neither does one customer's receiver (ADR 0416). It puts
// off, spending no attempt, a job that ends for a Provider call held back.
type providerShare struct{ river.MiddlewareDefaults }

func (*providerShare) Work(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) error {
	workers := Queues()[job.Queue].MaxWorkers
	ctx = httpcall.InWorkers(ctx, job.Queue, workers)
	err := doInner(providerexecutor.InWorkers(ctx, job.Queue, workers))
	if wait, ok := providerexecutor.Postponed(err); ok {
		return river.JobSnooze(wait)
	}
	return err
}
