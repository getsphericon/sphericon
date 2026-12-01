package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/eventretention"
)

// eventsRetentionBatch bounds the rows one DELETE of the tracking attempts removes so a large
// backlog never holds a long lock.
const eventsRetentionBatch = 2000

// PruneEventsArgs is the daily tick that deletes expired analytical Events
// (ADR 0019).
type PruneEventsArgs struct{}

func (PruneEventsArgs) Kind() string { return "events_retention" }

// PruneEventsWorker runs Event retention: it deletes analytical Events older than the window, with
// what is kept for the same window. Evidentiary Events are never deleted by age.
type PruneEventsWorker struct {
	river.WorkerDefaults[PruneEventsArgs]

	retention *eventretention.UseCase
}

// NewPruneEventsWorker builds the worker over the use case of Event retention.
func NewPruneEventsWorker(retention *eventretention.UseCase) *PruneEventsWorker {
	return &PruneEventsWorker{retention: retention}
}

func (w *PruneEventsWorker) Work(ctx context.Context, _ *river.Job[PruneEventsArgs]) error {
	p, err := w.retention.Prune(ctx)
	if err != nil {
		return err
	}
	if p != (eventretention.Pruned{}) {
		slog.InfoContext(ctx, "expired events pruned", "events", p.Events, "receipts", p.Receipts,
			"firings", p.Firings, "tombstones", p.Tombstones)
	}
	return nil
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
	return events.PruneAttempts(ctx, w.client, w.now(), eventsRetentionBatch)
}
