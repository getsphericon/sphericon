package needsattentionreport

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// Observe compares the current report with the prior observation under the same lock that
// protects subscription changes. An already queued job may find the last subscriber gone.
func (m *UseCase) Observe(ctx context.Context, s *ent.Scoped) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		subscribed, err := m.endpoints.SubscribesToAttention(ctx, l.Scope())
		if err != nil || !subscribed {
			return err
		}
		blocked, err := m.blocked(ctx, l.Scope())
		if err != nil {
			return err
		}
		return m.endpoints.RecordAttention(ctx, l, blocked)
	})
}

func (m *UseCase) blocked(ctx context.Context, s *ent.Scoped) ([]webhookendpoints.BlockedItem, error) {
	items, err := m.Items(ctx, s)
	if err != nil {
		return nil, err
	}
	var blocked []webhookendpoints.BlockedItem
	for _, item := range items {
		if item.Severity != SeverityBlocked {
			continue
		}
		if item.Subject == nil {
			return nil, fmt.Errorf("blocked attention item %s has no subject", item.Kind)
		}
		change := webhookendpoints.BlockedItem{Kind: events.AttentionKind(item.Kind), ObjectType: events.AttentionObjectType(item.Subject.Type), ObjectID: publicid.Encode(item.Subject.ID)}
		if item.Since != nil {
			change.StartedAt = *item.Since
		}
		blocked = append(blocked, change)
	}
	standing, err := m.holds.Standing(ctx, s)
	if err != nil {
		return nil, err
	}
	addStanding := func(kind events.AttentionKind, start time.Time) {
		blocked = append(blocked, webhookendpoints.BlockedItem{
			Kind: kind, ObjectType: events.AttentionObjectWorkspace,
			ObjectID: standing.WorkspacePublicID, StartedAt: start,
		})
	}
	if standing.SuspendedAt != nil {
		addStanding(events.AttentionWorkspaceSuspended, *standing.SuspendedAt)
	}
	if start := standing.StaffSince(); !start.IsZero() {
		addStanding(events.AttentionStaffHold, start)
	}
	return blocked, nil
}
