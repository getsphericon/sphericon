package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/throttle"
)

// PurgeAuthAttemptsArgs is the periodic tick that removes stale failed-attempt rows
// (ADR 0025): a row whose last failure is past its window no longer throttles
// anything, and without the purge the table would grow with every address ever tried.
type PurgeAuthAttemptsArgs struct{}

func (PurgeAuthAttemptsArgs) Kind() string { return "auth_attempts_purge" }

// prune purges the failed sign-in attempts past their window, by the Instance clock.
func (PurgeAuthAttemptsArgs) prune(ctx context.Context, d Deps) error {
	_, err := throttle.NewAttempts(d.Ent, d.Clock).Purge(ctx)
	return err
}
