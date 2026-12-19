package setupchecklist

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Subscribers completes the Workspace's setup in the transaction that records its first real send:
// one that a Broadcast, an Automation or a Transactional message made and the provider accepted.
// A Confirmation, a Preference and a Captured message do not count.
// ws latches the completion.
func Subscribers(ws *workspaces.Module) []events.Subscriber {
	return []events.Subscriber{{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			e, ok := ev.(*sendingevents.MessageOutcome)
			return ok && e.Action == systemevent.MessageSent && !e.Captured && completesSetup(e.Surface)
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, env events.Envelope, _ events.DomainEvent) error {
			return ws.MarkSetupCompleteIn(ctx, s, env.OccurredAt)
		},
	}}
}

func completesSetup(surface messagesurface.Surface) bool {
	switch surface {
	case messagesurface.Broadcast, messagesurface.Automation, messagesurface.Transactional:
		return true
	case messagesurface.Confirmation, messagesurface.Preference, messagesurface.Test:
		return false
	}
	return false
}
