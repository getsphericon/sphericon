package jobs_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

type failingArgs struct {
	Fault string `json:"fault"`
}

func (failingArgs) Kind() string { return "failing" }

// A failed job is logged once, as the application's error, and not at all when what failed is a
// customer's own receiver. A real client works the jobs: rivertest's worker has an error handler of
// its own.
func TestAFailedJobIsLoggedOnlyForAFaultOfTheApplication(t *testing.T) {
	faults := map[string]error{
		"receiver":    &webhook.DeliveryError{Kind: webhookerror.DNS},
		"application": errors.New("no such column"),
	}
	var logs strings.Builder
	cfg := &river.Config{Queues: map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 1}}, Workers: river.NewWorkers()}
	river.AddWorker(cfg.Workers, river.WorkFunc(func(_ context.Context, job *river.Job[failingArgs]) error { return faults[job.Args.Fault] }))
	jobs.LogTo(cfg, slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{ReplaceAttr: levelMessageAndError})))
	client, err := river.NewClient(riverdatabasesql.New(testhelper.RealDB(t)), cfg)
	require.NoError(t, err)
	failed, unsubscribe := client.Subscribe(river.EventKindJobFailed)
	t.Cleanup(unsubscribe)
	for fault := range faults {
		_, err := client.Insert(t.Context(), failingArgs{Fault: fault}, &river.InsertOpts{MaxAttempts: 1})
		require.NoError(t, err)
	}

	require.NoError(t, client.Start(context.WithoutCancel(t.Context())))
	for range faults {
		testhelper.Receive(t, failed, "a job did not fail")
	}
	require.NoError(t, client.Stop(context.WithoutCancel(t.Context())))

	lines := lo.Filter(strings.Split(logs.String(), "\n"), func(line string, _ int) bool { return strings.Contains(line, "errored") })
	assert.Equal(t, []string{`level=ERROR msg="river job errored" error="no such column"`}, lines)
}

func levelMessageAndError(_ []string, a slog.Attr) slog.Attr {
	if slices.Contains([]string{slog.LevelKey, slog.MessageKey, "error"}, a.Key) {
		return a
	}
	return slog.Attr{}
}
