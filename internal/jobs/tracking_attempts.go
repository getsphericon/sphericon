package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneTrackingAttemptsArgs deletes the tracking attempts past their own window: diagnostic
// payloads, which record no fact.
type PruneTrackingAttemptsArgs struct{}

func (PruneTrackingAttemptsArgs) Kind() string { return "tracking_attempts_prune" }

// run deletes the diagnostic payloads past their own window, by the Instance clock.
func (PruneTrackingAttemptsArgs) run(ctx context.Context, d *Deps) error {
	return trackingattempts.Prune(ctx, d.Unscoped, d.Clock(), drain.Size)
}
