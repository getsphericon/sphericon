package jobs

import (
	"context"
	"errors"
	"log/slog"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The job runner holds no domain rule (ADR 0107): whether an error ends a job or retries it is
// decided by its form alone. A module's refusal (validation.IsRefusal) is the job's final outcome,
// since the same input is refused again; any other error retries the job. A provider's word on a
// send is its adapter's to sort (ADR 0079): Outbound send holds the Integration on a refusal of the
// account, and the Notice worker ends its own job.

// RefusalsEnd is the worker middleware that ends a job refused for good, the one place that
// decides it: a refusal is cancelled (river.JobCancel), so it is not retried, and any other error
// goes on to river's retry and its ErrorHandler. river logs a cancel only at debug level, so the
// middleware logs it: the module said why. A subject that is not found is the ordinary end of a job
// whose row is gone, logged as information; any other refusal is a warning. A module whose job
// settles a record on its last attempt settles it on a refusal too, which no later attempt
// follows.
//
// An interrupted job is not ended, whatever its error: it is left to river with the cancellation in
// its error (jobrun.Interrupted), which puts it back with no attempt spent.
type RefusalsEnd struct {
	river.MiddlewareDefaults
}

var _ rivertype.WorkerMiddleware = (*RefusalsEnd)(nil)

func (*RefusalsEnd) Work(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) error {
	interrupted, err := jobrun.Interrupted(ctx, doInner(ctx))
	if interrupted || !validation.IsRefusal(err) {
		return err
	}
	level := slog.LevelWarn
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindNotFound {
		level = slog.LevelInfo
	}
	slog.Log(ctx, level, "river job refused, cancelled",
		slog.String("kind", job.Kind),
		slog.String("queue", job.Queue),
		slog.Int64("job_id", job.ID),
		slog.Int("attempt", job.Attempt),
		slog.Any("error", err),
	)
	return river.JobCancel(err)
}
