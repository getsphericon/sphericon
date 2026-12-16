package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// requestFreshLink sends a new proof of an older link's Destination when it can be reached.
func (u *UseCase) requestFreshLink(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) error {
	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return err
	}
	if err := liveWorkspace(ctx, s); err != nil {
		return err
	}
	if proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		return nil
	}
	fresh, err := u.freshLinkTarget(ctx, s, target, link)
	if err != nil {
		return err
	}
	return u.requests.Ask(ctx, s, fresh)
}

func (u *UseCase) freshLinkTarget(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (linktarget.Preference, error) {
	fresh := linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: target.Channel, Destination: target.Destination}
	switch target.Channel {
	case channels.Telegram:
		bot, err := u.preferenceBot(ctx, s, target, link)
		fresh.IntegrationID = bot
		return fresh, err
	case channels.Email, channels.SMS:
	}
	return fresh, nil
}

// preferenceBot reads the bot of the verified link, taking the oldest current Binding only after
// the message that supplied the link is gone.
func (u *UseCase) preferenceBot(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (int64, error) {
	if link.Fresh() {
		return link.IntegrationID(), nil
	}
	if target.OutboundMessageID != 0 {
		origin, err := u.out.FindOrigin(ctx, s, target.OutboundMessageID)
		if err != nil || origin.Found {
			return origin.IntegrationID, err
		}
	}
	row, err := bindings.NewReads().TelegramRecipient(ctx, s, target.Destination, 0)
	if err != nil || row == nil {
		return 0, err
	}
	return row.IntegrationID, nil
}

const wideningUnavailable = "unavailable"

// freshLinkOption is the proceed state for an older link whose Destination still has a Contact.
func (u *UseCase) freshLinkOption(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (widening string, reason *string, err error) {
	fresh, err := u.freshLinkTarget(ctx, s, target, link)
	if err != nil {
		return "", nil, err
	}
	availability, err := u.requests.AvailableFor(ctx, s, fresh)
	if err != nil {
		return "", nil, err
	}
	switch availability {
	case preferencerequests.Available:
		return "fresh_link", nil, nil
	case preferencerequests.CannotDeliver:
		return wideningUnavailable, new("cannot_deliver"), nil
	case preferencerequests.NoSender:
		return wideningUnavailable, new("no_sender"), nil
	case preferencerequests.Unavailable:
		return wideningUnavailable, nil, nil
	}
	return wideningUnavailable, nil, nil
}
