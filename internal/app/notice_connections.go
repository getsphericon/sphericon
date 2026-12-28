package app

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// noticeConnections tells Notice delivery whether what an event says of a Connection still holds.
// Notice delivery is identity's, below sending, and may not import it, so the wiring fills its port
// (ADR 0195).
type noticeConnections struct {
	notices *integrations.ConnectionNotices
}

func (c noticeConnections) Stands(ctx context.Context, s *ent.Scoped, ev events.DomainEvent) (bool, error) {
	return c.notices.Stands(ctx, s, ev)
}
