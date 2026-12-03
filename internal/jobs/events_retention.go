package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneEventsArgs is the daily tick that deletes expired analytical Events
// (ADR 0019).
type PruneEventsArgs struct{}

func (PruneEventsArgs) Kind() string { return "events_retention" }

// prune runs Event retention: the analytical Events, their receipts, the Rule Firings and the
// withdrawal tombstones past the window (eventretention.UseCase.Prune).
func (PruneEventsArgs) prune(ctx context.Context, d Deps) error {
	pruned, err := d.EventRetention.Prune(ctx)
	logDeleted(ctx, "expired events pruned", pruned.Events)
	logDeleted(ctx, "expired event receipts pruned", pruned.Receipts)
	logDeleted(ctx, "expired rule firings pruned", pruned.Firings)
	logDeleted(ctx, "expired withdrawal tombstones pruned", pruned.Tombstones)
	return err
}

// PruneTrackingAttemptsArgs expires diagnostic payloads independently of analytical Event retention.
type PruneTrackingAttemptsArgs struct{}

func (PruneTrackingAttemptsArgs) Kind() string { return "tracking_attempts_prune" }

// prune deletes the diagnostic payloads past their own window, by the Instance clock.
func (PruneTrackingAttemptsArgs) prune(ctx context.Context, d Deps) error {
	return events.PruneAttempts(ctx, d.Ent, d.Clock(), drain.Size)
}
