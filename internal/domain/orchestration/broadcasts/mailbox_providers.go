package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastfigure"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// mailboxProviders splits b's sent messages by the Mailbox provider of their recipient domain (ADR
// 0185), as its single read shows them. It is nil where there is nothing to split: off email, where
// a destination has no domain, and once message retention has frozen b's figures (ADR 0143), since
// its messages are gone and the frozen figures keep no split.
func (m *Module) mailboxProviders(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) ([]mailboxproviders.Figures, error) {
	switch b.Channel {
	case channels.SMS, channels.Telegram:
		return nil, nil
	case channels.Email:
		// An email address has a domain to split by.
	}
	frozen, err := s.BroadcastFigure().Query().Where(broadcastfigure.BroadcastID(b.ID)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if frozen {
		return nil, nil
	}
	return m.split.Of(ctx, s, outboundmessage.BroadcastID(b.ID))
}
