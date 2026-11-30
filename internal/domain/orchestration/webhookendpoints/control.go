package webhookendpoints

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// updateHealth owns an explicit enable/disable and any URL/filter edit made with it. Enable
// increments the durable generation even when already healthy: it is an explicit reset.
func (m *Module) updateHealth(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput, enabled bool) (Endpoint, error) {
	change := HealthChange{Trigger: Disable, At: m.now()}
	if enabled {
		change.Trigger = Enable
	}
	var saved *ent.WebhookEndpoint
	err := retryHealth(ctx, func() error {
		return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
			ts := l.Scope()
			before, err := withHealth(ctx, ts, id)
			if err != nil {
				return err
			}
			// Refused here, not retried: a stale revision stays stale (ADR 0119).
			if before.Revision != in.Revision {
				return ErrRevisionChanged
			}
			machine := HealthMachine(before, change, lifecycle.Storage[HealthState]{Write: func(ctx context.Context, _, _ HealthState) (bool, error) {
				// The endpoint moved since it was read: read again, and a stale revision is refused.
				u := ts.WebhookEndpoint().EditAt(id, before.Revision).Where(atHealth(before)...).Refusing(errHealthConflict, errHealthConflict)
				in.URL.ApplySet(u.SetURL)
				in.EventTypes.ApplySet(u.SetEventTypes)
				if enabled {
					u.ClearDisabledAt().ClearDisabledReason().AddHealthGeneration(1)
				} else if before.DisabledAt == nil {
					u.Where(webhookendpoint.DisabledAtIsNil()).
						SetDisabledAt(change.At).SetDisabledReason(webhookendpoint.DisabledReasonOwner)
				}
				if saved, err = u.Save(ctx); err != nil {
					return false, err
				}
				if enabled {
					// An enable starts a new run: the failures of the one before it go.
					h := atRun(ts, before)
					clearFailures(h)
					if err := swapRun(ctx, h); err != nil {
						return false, err
					}
				}
				return true, nil
			}})
			if err := machine.FireCtx(ctx, change.Trigger); err != nil {
				return err
			}
			return m.forgetUnsubscribed(ctx, l)
		})
	})
	if err != nil {
		return Endpoint{}, db.NotFoundAs(err, ErrNotFound)
	}
	return m.open(ctx, s, saved)
}
