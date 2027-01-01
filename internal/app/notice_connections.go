package app

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// noticeConnections reads for Notice delivery the Connection a Notice is about. Notice delivery is
// identity's, below sending, and may not import it, so the wiring fills its port (ADR 0195).
type noticeConnections struct {
	notices *integrations.ConnectionNotices
}

func (c noticeConnections) Tell(ctx context.Context, s *scoped.Scoped, ev events.DomainEvent) (*noticedelivery.ConnectionNow, error) {
	now, err := c.notices.Tell(ctx, s, ev)
	if err != nil || now == nil {
		return nil, err
	}
	return &noticedelivery.ConnectionNow{SendsNothing: now.SendsNothing, Held: now.Held, Page: now.Page}, nil
}

func (c noticeConnections) Told(ctx context.Context, s *scoped.Scoped, ev events.DomainEvent) (bool, error) {
	return c.notices.Told(ctx, s, ev)
}
