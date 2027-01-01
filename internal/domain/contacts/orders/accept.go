package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
)

const argDiffers = "Differs"

// ErrConflictingFact marks an order refusal caused by an already accepted financial fact.
var ErrConflictingFact = errors.New("order fact conflicts with an accepted financial fact")

var _ = db.Declare(db.Fault("orderfactidentity_workspace_id_identity_key", "financial identity bindings are inserted under the Workspace's Orders lock"))

// LockKey is the advisory lock of a Workspace's order facts: the intake (AcceptIn) and the
// recorder (orderrecording.UseCase.RecordFromEvent) hold it to the end of their transactions.
func LockKey(workspaceID int64) int64 { return postgres.WorkspaceKey("orders", workspaceID) }

// LockIntake takes the Workspace's Orders lock in the transaction s is bound to, to its end. An
// intake of a batch with an order fact takes it before its first write, a Contact's included, so
// the lock precedes every item's identity and Contact writes; AcceptIn takes it again for its own
// item, which waits for nothing.
func (m *Module) LockIntake(ctx context.Context, s *scoped.Scoped) error {
	if err := m.bus.LockIn(ctx, s, LockKey(s.WorkspaceID())); err != nil {
		return fmt.Errorf("lock the orders of the Workspace for intake: %w", err)
	}
	return nil
}

// AcceptIn checks the financial identities in the same transaction that publishes the Event,
// then publishes it: an identical retry, including a fresh client ID bound to an existing
// completion or refund, is not published, and a conflicting fact is refused. Ordinary Events keep
// the bus's usual deduplication. prepare runs once the Event is accepted and before it is
// published, for what the intake completes it with; an error from it refuses the Event. It reports
// whether the Event was ignored: an order Event of a feed the Workspace does not take succeeds, and
// nothing records it, now or before.
func (m *Module) AcceptIn(ctx context.Context, s *scoped.Scoped, ev *events.CollectedEvent, prepare func(context.Context) error) (bool, error) {
	if !Reports(ev) {
		return false, m.ordinary(ctx, s, ev, prepare)
	}
	// One transaction at a time takes order facts into a Workspace, as the recorder does: the
	// lock comes before the identity checks and writes.
	if err := m.LockIntake(ctx, s); err != nil {
		return false, err
	}
	input, err := inspect(ctx, s, ev)
	if err != nil {
		return false, err
	}
	if input.ignored {
		trackingintake.Ignore(ctx, i18n.T(i18n.WarningsLiveOtherFeed, nil))
		return true, nil
	}
	if input.conflict != noConflict {
		return false, errors.Join(eventintake.Reject(conflictReason(ev.Action, input.conflict)), ErrConflictingFact)
	}
	first := len(input.seen) == 0
	if ev.DedupID == "" && first {
		ev.DedupID = ulid.Make().String()
		input.eventKey = eventIdentityKey(s.WorkspaceID(), ev.DedupID)
		input.keys = append(input.keys, input.eventKey)
	}
	// The bus's own rejection is a plain error; it is worded as the refusal it is here (ADR 0263).
	return false, eventintake.Refusal(m.bus.ReserveAndPublishIn(ctx, s, ev, func(ctx context.Context, available bool) (bool, error) {
		if input.eventKey != "" && !input.seen[input.eventKey] && !available {
			return false, eventintake.Reject(i18n.Msg(i18n.ErrorsOrderFactEventConflict, nil))
		}
		at := input.occurred
		if at == "" {
			ev.OccurredAt = m.now().UTC()
			at = ev.OccurredAt.Format(time.RFC3339Nano)
		}
		linesDigest := lo.EmptyableToPtr(input.boundLinesDigest)
		var bindings []*scoped.OrderFactIdentityScopedCreate
		for _, key := range input.keys {
			if !input.seen[key] {
				binding := s.OrderFactIdentity().Create().SetIdentityKey(key).SetFingerprint(input.fingerprint).
					SetCurrency(input.currency).SetOccurrenceTime(at)
				optional.Set(linesDigest, binding.SetLinesDigest)
				bindings = append(bindings, binding)
			}
		}
		if len(bindings) > 0 {
			if err := s.OrderFactIdentity().CreateBulk(bindings...).Exec(ctx); err != nil {
				return false, fmt.Errorf("bind the financial identities: %w", err)
			}
		}
		if !first {
			trackingintake.Duplicate(ctx)
			return false, nil
		}
		return true, prepare(ctx)
	}))
}

// An ordinary Event keeps its receipt deduplication unless that client ID already names a
// financial fact. Waiting on the receipt before the lookup also observes a racing acceptance.
func (m *Module) ordinary(ctx context.Context, s *scoped.Scoped, ev *events.CollectedEvent, prepare func(context.Context) error) error {
	return eventintake.Refusal(m.bus.ReserveAndPublishIn(ctx, s, ev, func(ctx context.Context, available bool) (bool, error) {
		if ev.DedupID != "" {
			key := eventIdentityKey(s.WorkspaceID(), ev.DedupID)
			bound, err := s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKey(key)).Exist(ctx)
			if err != nil {
				return false, fmt.Errorf("check the Event's financial identity: %w", err)
			}
			if bound {
				return false, eventintake.Reject(i18n.Msg(i18n.ErrorsEventFinancialConflict, nil))
			}
		}
		if !available {
			trackingintake.Duplicate(ctx)
			return false, nil
		}
		return true, prepare(ctx)
	}))
}

// conflictReason words how an Event disagrees with an accepted financial identity: it names what
// differs, never the accepted value. It advises a new Order Updated only where one corrects the
// Order, which is its purchase amount and lines (balance.apply, restate): an accepted refund and a
// cancellation are final whatever differs, and neither a currency nor the time of an accepted fact is
// corrected by one.
func conflictReason(action string, conflict disagreement) i18n.Text {
	switch action {
	case ActionRefunded:
		return i18n.Msg(i18n.ErrorsOrderFactRefundConflict, map[string]any{argDiffers: differing(conflict)})
	case ActionCancelled:
		return i18n.Msg(i18n.ErrorsOrderFactCancellationConflict, map[string]any{argDiffers: differing(conflict)})
	}
	switch conflict {
	case conflictLines:
		return i18n.Msg(i18n.ErrorsOrderFactLinesConflict, nil)
	case conflictTime:
		return i18n.Msg(i18n.ErrorsOrderFactTimeConflict, nil)
	case conflictCurrency:
		return i18n.Msg(i18n.ErrorsOrderFactCurrencyConflict, nil)
	case noConflict, conflictFact:
		// The sentence below; AcceptIn asks for no words when there is no conflict.
	}
	return i18n.Msg(i18n.ErrorsOrderFactConflict, nil)
}

// differing names what differs, for the refusal of a fact that nothing corrects.
func differing(conflict disagreement) i18n.Text {
	switch conflict {
	case conflictLines:
		return i18n.Msg(i18n.ErrorsOrderFactDiffersLines, nil)
	case conflictTime:
		return i18n.Msg(i18n.ErrorsOrderFactDiffersTime, nil)
	case conflictCurrency:
		return i18n.Msg(i18n.ErrorsOrderFactDiffersCurrency, nil)
	case noConflict, conflictFact:
		// The sentence below, as in conflictReason.
	}
	return i18n.Msg(i18n.ErrorsOrderFactDiffersFact, nil)
}
