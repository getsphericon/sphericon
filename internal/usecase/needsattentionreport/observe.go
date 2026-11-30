package needsattentionreport

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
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

func (m *UseCase) blocked(ctx context.Context, s *ent.Scoped) ([]events.AttentionChange, error) {
	items, err := m.Items(ctx, s)
	if err != nil {
		return nil, err
	}
	var blocked []events.AttentionChange
	for _, item := range items {
		if item.Severity != SeverityBlocked {
			continue
		}
		if item.Subject == nil {
			return nil, fmt.Errorf("blocked attention item %s has no subject", item.Kind)
		}
		change := events.AttentionChange{WorkspaceID: s.WorkspaceID(), Kind: string(item.Kind), ObjectType: string(item.Subject.Type), ObjectID: publicid.Encode(item.Subject.ID)}
		if item.Since != nil {
			change.StartedAt = *item.Since
		}
		blocked = append(blocked, change)
	}
	standing, err := m.holds.Standing(ctx, s)
	if err != nil {
		return nil, err
	}
	addStanding := func(kind string, start time.Time) {
		blocked = append(blocked, events.AttentionChange{
			WorkspaceID: s.WorkspaceID(), Kind: kind, ObjectType: "workspace",
			ObjectID: standing.WorkspacePublicID, StartedAt: start,
		})
	}
	if standing.SuspendedAt != nil {
		addStanding("workspaceSuspended", *standing.SuspendedAt)
	}
	if start := standing.StaffSince(); !start.IsZero() {
		addStanding("staffHold", start)
	}
	return blocked, nil
}
