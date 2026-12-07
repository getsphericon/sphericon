package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneTrackingAttemptsArgs expires diagnostic payloads on their own window.
type PruneTrackingAttemptsArgs struct{}

func (PruneTrackingAttemptsArgs) Kind() string { return "tracking_attempts_prune" }

// prune deletes the diagnostic payloads past their own window, by the Instance clock.
func (PruneTrackingAttemptsArgs) prune(ctx context.Context, d Deps) error {
	return events.PruneAttempts(ctx, d.Ent, d.Clock(), drain.Size)
}
