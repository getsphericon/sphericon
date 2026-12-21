package preferencerequests

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// LinkInput is a checked Preference page link and its normalized target.
type LinkInput struct {
	Link   messagetoken.UnsubLink
	Target linktarget.Unsubscribe
}

// AskFromLink sends a new proof when the existing link has no fresh proof and its Destination is reachable.
func (m *Module) AskFromLink(ctx context.Context, s *ent.Scoped, in LinkInput, proof destinationproof.Proof) error {
	if proof.Matches(s.WorkspaceID(), in.Target.Channel, in.Target.Destination) {
		return nil
	}
	fresh, err := m.freshLinkTarget(ctx, s, in.Target, in.Link)
	if err != nil {
		return err
	}
	return m.Ask(ctx, s, fresh)
}

// AvailabilityFromLink tells whether the Destination of a checked link can receive a fresh link.
func (m *Module) AvailabilityFromLink(ctx context.Context, s *ent.Scoped, in LinkInput) (Availability, error) {
	fresh, err := m.freshLinkTarget(ctx, s, in.Target, in.Link)
	if err != nil {
		return Unavailable, err
	}
	return m.AvailableFor(ctx, s, fresh)
}

func (m *Module) freshLinkTarget(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (linktarget.Preference, error) {
	fresh := linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: target.Channel, Destination: target.Destination}
	switch target.Channel {
	case channels.Telegram:
		bot, err := m.out.PreferenceBot(ctx, s, target, link)
		fresh.IntegrationID = bot
		return fresh, err
	case channels.Email, channels.SMS:
	}
	return fresh, nil
}
