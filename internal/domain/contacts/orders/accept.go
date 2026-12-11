package orders

import (
	"context"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
)

var _ = db.Declare(db.Fault("orderfactidentity_workspace_id_identity_key", "financial identity bindings are inserted under the Workspace's Orders lock"))

// LockKey is the advisory lock of a Workspace's order facts: the intake (AcceptIn) and the
// recorder (events.RecordOrder) hold it to the end of their transactions.
func LockKey(workspaceID int64) int64 { return postgres.WorkspaceKey("orders", workspaceID) }

// AcceptIn checks the financial identities in the same transaction that publishes the Event.
// It returns false for an identical retry, including a fresh client ID bound to an existing
// completion or refund. Ordinary Events keep the bus's usual deduplication.
func (m *Module) AcceptIn(ctx context.Context, s *ent.Scoped, ev *events.CollectedEvent) (bool, error) {
	if !IsOrderAction(ev.Action) {
		return m.ordinary(ctx, s, ev)
	}
	// One transaction at a time takes order facts into a Workspace, as the recorder does: the
	// lock comes before the identity checks and writes.
	if err := m.bus.LockIn(ctx, s, LockKey(s.WorkspaceID())); err != nil {
		return false, fmt.Errorf("lock the orders of the Workspace for intake: %w", err)
	}
	input, err := inspect(ctx, s, ev)
	if err != nil {
		return false, err
	}
	if input.conflict {
		return false, events.Reject("order fact conflicts with an accepted financial identity")
	}
	first := len(input.seen) == 0
	if ev.DedupID == "" && first {
		ev.DedupID = ulid.Make().String()
		input.eventKey = financialKey(s.WorkspaceID(), "event", ev.DedupID)
		input.keys = append(input.keys, input.eventKey)
	}
	if input.eventKey != "" && !input.seen[input.eventKey] {
		available, err := m.bus.ClaimCollectedIDIn(ctx, s, ev)
		if err != nil {
			return false, err
		}
		if !available {
			return false, events.Reject("order fact conflicts with an accepted Event identity")
		}
	}
	at := input.occurred
	if at == "" {
		ev.OccurredAt = m.now().UTC()
		at = ev.OccurredAt.Format(time.RFC3339Nano)
	}
	for _, key := range input.keys {
		if !input.seen[key] {
			err := s.OrderFactIdentity().Create().SetIdentityKey(key).SetFingerprint(input.fingerprint).
				SetCurrency(input.currency).SetOccurrenceTime(at).Exec(ctx)
			if err != nil {
				return false, fmt.Errorf("bind the financial identity: %w", err)
			}
		}
	}
	if !first {
		trackingintake.Duplicate(ctx)
	}
	return first, nil
}

// An ordinary Event keeps its receipt deduplication unless that client ID already names a
// financial fact. Waiting on the receipt before the lookup also observes a racing acceptance.
func (m *Module) ordinary(ctx context.Context, s *ent.Scoped, ev *events.CollectedEvent) (bool, error) {
	if ev.DedupID == "" {
		return true, nil
	}
	first, err := m.bus.ClaimCollectedIDIn(ctx, s, ev)
	if err != nil {
		return false, err
	}
	key := financialKey(s.WorkspaceID(), "event", ev.DedupID)
	bound, err := s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKey(key)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check the Event's financial identity: %w", err)
	}
	if bound {
		return false, events.Reject("event conflicts with an accepted financial identity")
	}
	if !first {
		trackingintake.Duplicate(ctx)
	}
	return first, nil
}
