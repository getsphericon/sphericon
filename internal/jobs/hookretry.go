package jobs

import (
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// hookRetries is the WorkerDefaults of a job that calls out over HTTP (a Webhook delivery, an
// Automation's HTTP step, a Rule's http Action): its retries follow webhook.HookNextRetry, days
// rather than river's default hours, spread by jitter. Its args insert with the matching
// webhook.HookMaxAttempts.
type hookRetries[T river.JobArgs] struct {
	river.WorkerDefaults[T]

	jitter webhook.HookJitter
}

func (h hookRetries[T]) NextRetry(job *river.Job[T]) time.Time {
	if job.AttemptedAt == nil {
		return time.Time{} // river falls back to its default
	}
	return webhook.HookNextRetry(*job.AttemptedAt, job.Attempt, h.jitter)
}
