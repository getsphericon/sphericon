package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/usecase/eventretention"
)

// PruneEventsArgs is the daily tick that deletes expired analytical Events
// (ADR 0019).
type PruneEventsArgs struct{}

func (PruneEventsArgs) Kind() string { return "events_retention" }

// PruneEventsWorker runs Event retention: the analytical Events, their receipts and the Rule
// Firings past the window (eventretention.UseCase.Prune).
type PruneEventsWorker struct {
	river.WorkerDefaults[PruneEventsArgs]

	retention *eventretention.UseCase
}

// NewPruneEventsWorker builds the tick over the use case.
func NewPruneEventsWorker(retention *eventretention.UseCase) *PruneEventsWorker {
	return &PruneEventsWorker{retention: retention}
}

func (w *PruneEventsWorker) Work(ctx context.Context, _ *river.Job[PruneEventsArgs]) error {
	pruned, err := w.retention.Prune(ctx)
	logDeleted(ctx, "expired events pruned", pruned.Events)
	logDeleted(ctx, "expired event receipts pruned", pruned.Receipts)
	logDeleted(ctx, "expired rule firings pruned", pruned.Firings)
	return err
}

// logPruned is the end of a prune job: its error, or else what it pruned, logged when it pruned
// any rows.
func logPruned[N int | int64](ctx context.Context, msg string, deleted N, err error) error {
	if err != nil {
		return err
	}
	logDeleted(ctx, msg, deleted)
	return nil
}

// logDeleted logs what a prune deleted, when it deleted any rows.
func logDeleted[N int | int64](ctx context.Context, msg string, deleted N) {
	if deleted > 0 {
		slog.InfoContext(ctx, msg, "deleted", deleted)
	}
}

// PruneTrackingAttemptsArgs expires diagnostic payloads independently of analytical Event retention.
type PruneTrackingAttemptsArgs struct{}

func (PruneTrackingAttemptsArgs) Kind() string { return "tracking_attempts_prune" }

type PruneTrackingAttemptsWorker struct {
	river.WorkerDefaults[PruneTrackingAttemptsArgs]

	client *ent.Client
	now    func() time.Time
}

func NewPruneTrackingAttemptsWorker(client *ent.Client, now func() time.Time) *PruneTrackingAttemptsWorker {
	return &PruneTrackingAttemptsWorker{client: client, now: now}
}

func (w *PruneTrackingAttemptsWorker) Work(ctx context.Context, _ *river.Job[PruneTrackingAttemptsArgs]) error {
	return events.PruneAttempts(ctx, w.client, w.now(), drain.Size)
}
