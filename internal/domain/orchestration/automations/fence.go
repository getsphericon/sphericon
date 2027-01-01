package automations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Fencer runs a step's side effect (a mail, an HTTP call) so that it is ordered against an
// exit of the Enrollment: lifecycle.ErrInvalidTransition when the Enrollment was no longer active
// when the effect would have started (then effect did not run), otherwise effect's own error.
// pause lets the fence go while the effect waits and has done nothing outside yet, and takes it
// again, with the same error for an Enrollment that ended meanwhile.
type Fencer func(ctx context.Context, s *scoped.Scoped, runID int64, effect Effect) error

// Effect is a side effect a Fencer runs. pause is nil where nothing is held.
type Effect func(ctx context.Context, pause outboundmessages.Pause) error

// FenceOn is the Fencer of a database with real connections (ADR 0046): effect runs while a
// share lock is held on the Enrollment's row, taken only if the row is still `active`. Every
// move out of `active` is an UPDATE of that row, and an UPDATE waits for a share lock, so
//
//   - an exit that arrives while the effect is in flight returns only after it finished: the
//     effect is ordered before the exit, never after it;
//   - an exit committed before the lock is seen under it (the lock's WHERE is re-checked once a
//     concurrent update commits), so the effect never starts.
//
// The lock lives on a transaction of its own that does nothing else, and effect runs on the
// pool's other connections as it always did: the step's compare-and-swap that follows (advanceRun,
// completeRun, failRun) is made after the lock is released, so it cannot wait on itself, and the
// outbound claim, lease and idempotency key are untouched. The hold lasts as long as effect
// runs, which the job's context, the provider's and the HTTP client's timeouts bound; the
// transaction ends when effect returns or ctx is done. Only the lock is read-only, so there is
// nothing to commit.
//
// A send that waits for its slot under a Provider limit per second (ADR 0409) pauses the fence:
// the transaction ends for the wait, so neither the Enrollment's row nor a connection is held, an
// exit goes through at once, and the lock taken after the wait refuses the send if one did.
//
// The lock needs one pool connection beyond the effect's own for the effect's duration.
func FenceOn(client *scoped.Unscoped) Fencer {
	return func(ctx context.Context, s *scoped.Scoped, runID int64, effect Effect) error {
		tx, err := lockRun(ctx, client, s, runID)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()

		return effect(ctx, func(ctx context.Context, wait func(context.Context) error) error {
			_ = tx.Rollback()
			if err := wait(ctx); err != nil {
				return err
			}
			held, err := lockRun(ctx, client, s, runID)
			if err != nil {
				return err
			}
			tx = held
			return nil
		})
	}
}

// lockRun opens the fence's transaction and takes the share lock on the Enrollment's row in it:
// lifecycle.ErrInvalidTransition when the Enrollment is no longer active.
func lockRun(ctx context.Context, client *scoped.Unscoped, s *scoped.Scoped, runID int64) (*ent.Tx, error) {
	tx, err := client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("fence run %d: %w", runID, err)
	}
	locked, err := s.InTx(tx.Client(), nil).AutomationRun().Query().
		Where(automationrun.ID(runID), automationrun.ProgressStateEQ(runstate.ProgressStateActive)).
		ForShare().
		IDs(ctx)
	if err == nil && len(locked) == 0 {
		err = lifecycle.ErrInvalidTransition
	}
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("fence run %d: %w", runID, err)
	}
	return tx, nil
}
