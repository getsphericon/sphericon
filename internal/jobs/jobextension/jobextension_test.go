package jobextension_test

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
)

type greetArgs struct {
	Name string `json:"name"`
}

func (greetArgs) Kind() string { return "greet" }

type greetMiddleware struct{ river.MiddlewareDefaults }

func (*greetMiddleware) Work(ctx context.Context, _ *rivertype.JobRow, doInner func(context.Context) error) error {
	return doInner(ctx)
}

type greetWorker struct {
	river.WorkerDefaults[greetArgs]

	greeted []string
}

func (*greetWorker) Middleware(*rivertype.JobRow) []rivertype.WorkerMiddleware {
	return []rivertype.WorkerMiddleware{&greetMiddleware{}}
}

func (*greetWorker) Timeout(job *river.Job[greetArgs]) time.Duration {
	return time.Duration(len(job.Args.Name)) * time.Second
}

func (*greetWorker) NextRetry(job *river.Job[greetArgs]) time.Time {
	return job.CreatedAt.Add(time.Duration(len(job.Args.Name)) * time.Minute)
}

func (w *greetWorker) Work(_ context.Context, job *river.Job[greetArgs]) error {
	w.greeted = append(w.greeted, job.Args.Name)
	return nil
}

// The worker a test works a job with behaves as the one production adds to river: the typed
// worker's middleware, timeout, next retry and work, over the args river stored.
func TestTheErasedWorkerIsTheTypedWorkerOverEncodedArgs(t *testing.T) {
	worker := &greetWorker{}
	registration := jobextension.OfInstance(worker)
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	job := &river.Job[jobextension.RawArgs]{
		JobRow: &rivertype.JobRow{CreatedAt: created},
		Args:   jobextension.RawArgs{RawMessage: []byte(`{"name":"Ada"}`)},
	}

	err := registration.Raw.Work(t.Context(), job)
	timeout := registration.Raw.Timeout(job)
	nextRetry := registration.Raw.NextRetry(job)
	middleware := registration.Raw.Middleware(job.JobRow)

	require.NoError(t, err)
	assert.Equal(t, "greet", registration.Kind)
	assert.Equal(t, []string{"Ada"}, worker.greeted)
	assert.Equal(t, 3*time.Second, timeout)
	wantRetry := created.Add(3 * time.Minute)
	assert.Equal(t, wantRetry, nextRetry)
	assert.Equal(t, []rivertype.WorkerMiddleware{&greetMiddleware{}}, middleware)
}
