package integrations

import (
	"context"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ConnectionNotices reads what the Notice of a change of a Connection's sending is told against,
// when the Notice is issued (ADR 0327).
type ConnectionNotices struct {
	connections *connections.Module
	attention   *Attention
}

// NewConnectionNotices builds the reads over what Needs attention shows.
func NewConnectionNotices(accounts *connections.Module, attention *Attention) *ConnectionNotices {
	return &ConnectionNotices{connections: accounts, attention: attention}
}

// Stands reports whether what ev says of a Connection still holds, of a Connection, or an
// Integration, that Needs attention shows. An event of anything else stands.
func (m *ConnectionNotices) Stands(ctx context.Context, s *ent.Scoped, ev events.DomainEvent) (bool, error) {
	switch e := ev.(type) {
	case *sendingevents.ConnectionSendingStopped:
		if e.IntegrationID != 0 {
			refused, err := m.attention.Refused(ctx, s)
			return slices.ContainsFunc(refused, func(row *ent.Integration) bool { return row.ID == e.IntegrationID }), err
		}
		standing, listed, err := m.standing(ctx, s, e.ConnectionID)
		return listed && slices.Contains(standing.Holds(), e.Reason), err
	case *sendingevents.ConnectionProbationStarted:
		standing, listed, err := m.standing(ctx, s, e.ConnectionID)
		return listed && standing.Enforcement == providers.EnforcementProbation && standing.Hold() == "", err
	case *sendingevents.ConnectionSendingResumed:
		standing, listed, err := m.standing(ctx, s, e.ConnectionID)
		return listed && standing.Hold() == "", err
	default:
		return true, nil
	}
}

// standing is the standing of the Connection id, listed false when Needs attention does not show it.
func (m *ConnectionNotices) standing(ctx context.Context, s *ent.Scoped, id int64) (providerlimit.Standing, bool, error) {
	rows, err := m.connections.StandingsOf(ctx, s, id)
	if err != nil || len(rows) == 0 {
		return providerlimit.Standing{}, false, err
	}
	return providerlimit.StandingOf(rows[0]), true, nil
}
