package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// eventsRetentionBatch bounds the rows one DELETE removes so a large backlog
// never holds a long lock.
const eventsRetentionBatch = 2000

// PruneEventsArgs is the daily tick that deletes expired analytical Events
// (ADR 0019).
type PruneEventsArgs struct{}

func (PruneEventsArgs) Kind() string { return "events_retention" }

// PruneEventsWorker deletes analytical Events older than the retention window, with the Rule
// Firings and the receipts of external facts kept for the same window.
// Evidentiary Events are never deleted by age. It is instance-wide, so it holds
// the raw ent client; a zero retention disables it.
type PruneEventsWorker struct {
	river.WorkerDefaults[PruneEventsArgs]

	ent       *ent.Client
	rules     *rules.Module
	retention time.Duration
	now       func() time.Time
}

// NewPruneEventsWorker builds the prune of analytical Events older than retention (0 disables it),
// by the Instance clock now; firings, the Rules module, prunes its Firings by the same window.
func NewPruneEventsWorker(client *ent.Client, firings *rules.Module, retention time.Duration, now func() time.Time) *PruneEventsWorker {
	return &PruneEventsWorker{ent: client, rules: firings, retention: retention, now: now}
}

func (w *PruneEventsWorker) Work(ctx context.Context, _ *river.Job[PruneEventsArgs]) error {
	deleted, err := events.PruneEvents(ctx, w.ent, w.retention, eventsRetentionBatch, w.now())
	if err := logPruned(ctx, "expired events pruned", deleted, err); err != nil {
		return err
	}
	receipts, err := events.PruneReceipts(ctx, w.ent, w.retention, eventsRetentionBatch, w.now())
	if err := logPruned(ctx, "expired event receipts pruned", receipts, err); err != nil {
		return err
	}
	firings, err := w.rules.PruneFirings(ctx, w.ent, w.retention, eventsRetentionBatch)
	return logPruned(ctx, "expired rule firings pruned", firings, err)
}

// logPruned is the end of a prune job: its error, or else what it pruned, logged when it pruned
// any rows.
func logPruned[N int | int64](ctx context.Context, msg string, deleted N, err error) error {
	if err != nil {
		return err
	}
	if deleted > 0 {
		slog.InfoContext(ctx, msg, "deleted", deleted)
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
