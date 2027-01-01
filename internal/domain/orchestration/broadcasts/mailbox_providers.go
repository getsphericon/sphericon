package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// mailboxProviders splits b's sent messages by the Mailbox provider of their recipient domain (ADR
// 0185), as its single read shows them, at any age (ADR 0215). It is nil off email, where a
// destination has no domain to split by.
func (v *Views) mailboxProviders(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) ([]mailboxproviders.Figures, error) {
	switch b.Channel {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return nil, nil
	case channels.Email:
		// An email address has a domain to split by.
	}
	return v.split.Of(ctx, s, outboundmessage.BroadcastID(b.ID))
}
