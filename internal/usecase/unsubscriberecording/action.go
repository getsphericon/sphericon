package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ActionOptOutInput is an opt-out a Rule's Action records for a Contact (ADR 0277): the Channel of
// its Destination and the Sending source it leaves.
type ActionOptOutInput struct {
	ContactID int64
	Channel   channels.Channel
	Source    sendingsource.Source
}

// OptOutByAction records, now, the opt-out of the Contact's own Destination on the Channel from the
// source, `via` `action` (events.UnsubscribedByAction), as OptOutContact does for a member: through
// the same recording of an opt-out by hand. An opt-out of `everything` withdraws the
// Confirmation and follows the same Event publication as other routes. On Telegram it applies
// to the Telegram user of each of the Contact's own chats, covering every bot. A Contact with no
// Destination on the Channel gets ErrNoDestination. The source is held to the Workspace's
// Automations, archived or not, as the API's is:
// one archived after the Rule was saved is still a source to leave. An opt-out that already
// stands changes nothing, so a Firing run again records no second one. It is the caller's
// ctx that says what caused it (events.CausedBy), so that the Event it records fires no Rule.
func (u *Hand) OptOutByAction(ctx context.Context, s *scoped.Scoped, in ActionOptOutInput) error {
	destinations, err := u.consent.Destinations(ctx, s, in.ContactID, in.Channel)
	if err != nil {
		return err
	}
	if len(destinations) == 0 {
		return ErrNoDestination
	}
	if err := u.checkActionSource(ctx, s, in); err != nil {
		return err
	}
	// Each opt-out is its own transaction and idempotent, so a retry after a failure part way
	// through a Contact's Telegram users records the rest.
	for _, d := range destinations {
		optOut := OptOutInput{Channel: in.Channel, Destination: d, Source: in.Source, Via: events.UnsubscribedByAction}
		if err := u.optOutOffered(ctx, s, optOut); err != nil {
			return err
		}
	}
	return nil
}

func (u *Hand) checkActionSource(ctx context.Context, s *scoped.Scoped, in ActionOptOutInput) error {
	switch in.Channel {
	case channels.Email:
		return u.checkEmailHandSource(ctx, s, in.Source)
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	return u.checkSource(ctx, s, in.Source)
}
