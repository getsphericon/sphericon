package webhookendpoints

import (
	"context"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// toggle is the owner's enable or disable that an Update adds to its edit: the machine moves the
// endpoint's health and its write saves the edit with the move's columns, conditional on the health
// read here. Enable increments the durable generation even when already healthy: it is an explicit
// reset, it ends the pause of the receiver for every endpoint of its URL, and it queues what waits for the
// endpoint (Requeue).
func (m *Module) toggle(ctx context.Context, ts *scoped.Scoped, edit *scoped.WebhookEndpointScopedUpdateOne, id int64, revision *int64, enabled bool) (*ent.WebhookEndpoint, error) {
	before, err := withHealth(ctx, ts, id)
	if err != nil {
		return nil, err
	}
	// Refused here, not retried: a stale revision stays stale (ADR 0119). None named, the last write
	// wins (ADR 0205).
	if revision != nil && before.Revision != *revision {
		return nil, ErrRevisionChanged
	}
	change := HealthChange{Trigger: Disable, At: m.now(), Reason: webhookdisabled.ReasonOwner}
	if enabled {
		change = HealthChange{Trigger: Enable, At: m.now()}
	}
	// The endpoint moved since it was read: read again, and a stale revision is refused.
	edit.Where(atHealth(before)...).Refusing(errHealthConflict, errHealthConflict)
	var saved *ent.WebhookEndpoint
	machine := HealthMachine(before, change, HealthWrites{
		Enable: lifecycle.Storage[HealthState]{Write: func(ctx context.Context, _, _ HealthState) (bool, error) {
			edit.ClearDisabledAt().ClearDisabledReason().AddHealthGeneration(1)
			var err error
			if saved, err = edit.Save(ctx); err != nil {
				return false, err
			}
			// An enable starts a new run: the failures of the one before it go.
			run := atRun(ts, before)
			clearFailures(run)
			clearPause(run)
			err = swapRun(ctx, run)
			return err == nil, err
		}},
		Disable: lifecycle.Storage[HealthState]{Write: func(ctx context.Context, from, to HealthState) (bool, error) {
			if from != to {
				edit.SetDisabledAt(change.At).SetDisabledReason(change.Reason)
			}
			var err error
			saved, err = edit.Save(ctx)
			return err == nil, err
		}},
	})
	if err := machine.FireCtx(ctx, change.Trigger); err != nil {
		return nil, err
	}
	if !enabled {
		return saved, nil
	}
	if err := m.endPauseOfOthers(ctx, ts, saved); err != nil {
		return nil, err
	}
	// What waits goes out, a delivery that waits for its next try included (ADR 0418).
	return saved, m.bus.EnqueueIn(ctx, ts, RequeueArgs{WorkspaceID: saved.WorkspaceID, EndpointID: id, Retries: true}, nil)
}
