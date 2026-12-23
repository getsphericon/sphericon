package needsattentionreport

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
)

// Observe compares the current report with the prior observation under the same lock that
// protects subscription changes. An already queued job may find the last subscriber gone.
func (m *UseCase) Observe(ctx context.Context, s *ent.Scoped) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		subscribed, err := m.endpoints.SubscribesToAttention(ctx, l.Scope())
		if err != nil {
			return err
		}
		if !subscribed {
			return m.observation.Forget(ctx, l)
		}
		blocked, err := m.blocked(ctx, l.Scope())
		if err != nil {
			return err
		}
		return m.observation.Record(ctx, l, blocked)
	})
}

// blocked is the blocked items of the report and the Workspace's own standing, both read from one
// read of its row. Only the readers that can yield a blocked item run.
func (m *UseCase) blocked(ctx context.Context, s *ent.Scoped) ([]attentionobservation.BlockedItem, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	items, err := m.items(ctx, s, ws, lo.Filter(m.readers(), func(r reader, _ int) bool { return r.mayBlock() }), oneAtATime)
	if err != nil {
		return nil, err
	}
	var blocked []attentionobservation.BlockedItem
	// aboutWorkspace adds a blocked item whose object is the Workspace itself: its standing, or a
	// missing postal address or Consent statement (ADR 0209, ADR 0268). A zero start is the first observation's.
	aboutWorkspace := func(kind orchestrationevents.AttentionKind, start time.Time) {
		blocked = append(blocked, attentionobservation.BlockedItem{
			Kind: kind, ObjectType: orchestrationevents.AttentionObjectWorkspace,
			ObjectID: strconv.FormatInt(s.WorkspaceID(), 10), StartedAt: start,
		})
	}
	// The contract's webhook enums spread the report's own, so a kind and an object type keep their names.
	for i := range items {
		item := &items[i]
		if item.Severity != SeverityBlocked {
			continue
		}
		start := lo.FromPtr(item.Since)
		if item.Kind == KindPostalAddressMissing || item.Kind == KindConsentStatementMissing {
			aboutWorkspace(orchestrationevents.AttentionKind(item.Kind), start)
			continue
		}
		if item.Subject == nil {
			return nil, fmt.Errorf("blocked attention item %s has no subject", item.Kind)
		}
		blocked = append(blocked, attentionobservation.BlockedItem{
			Kind: orchestrationevents.AttentionKind(item.Kind), ObjectType: orchestrationevents.AttentionObjectType(item.Subject.Type),
			ObjectID: strconv.FormatInt(item.Subject.ID, 10), StartedAt: start, Bounces: attentionBounces(item.Bounces),
		})
	}
	standing, err := m.holds.StandingWith(ctx, s, ws)
	if err != nil {
		return nil, err
	}
	if standing.SuspendedAt != nil {
		aboutWorkspace(orchestrationevents.AttentionWorkspaceSuspended, *standing.SuspendedAt)
	}
	if start := standing.StaffSince(); !start.IsZero() {
		aboutWorkspace(orchestrationevents.AttentionStaffHold, start)
	}
	return blocked, nil
}

// attentionBounces is the hard bounces of an item as the webhook's event carries them.
func attentionBounces(b *Bounces) *orchestrationevents.AttentionBounces {
	if b == nil {
		return nil
	}
	return &orchestrationevents.AttentionBounces{HardBounces: b.HardBounces, Sent: b.Sent, Left: b.Left}
}
