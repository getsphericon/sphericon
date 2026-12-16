package unsubscriberecording

import (
	"cmp"
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Intake: opt-outs recorded by an authenticated caller (an API token, an agent over MCP) rather
// than by a signed link. They only narrow reach, so the agent may use them (ADR 0016); the one
// widening is the evidence of consent the customer collected (the confirmations' Confirm, ADR 0077),
// which never lifts an opt-out.

// ErrUnknownAutomation refuses an Automation's source that names no Automation of this Workspace.
var ErrUnknownAutomation = validation.RefuseField(fieldname.SendingSource, "consent: unknown automation in sendingSource", i18n.ErrorsSendingSourceAutomationUnknown)

// ErrUnknownTopic refuses a Topic's source that names no Topic of this Workspace.
var ErrUnknownTopic = validation.RefuseField(fieldname.SendingSource, "consent: unknown topic in sendingSource", i18n.ErrorsSendingSourceTopicUnknown)

// OptOutInput is an opt-out recorded by hand: the Channel, the destination that opted out and the
// sending source it opted out of. The zero Source is `everything` on telegram and sms, the only
// source they take, and a refusal on email, where the caller names what the person left (ADR 0277).
type OptOutInput struct {
	Channel     channels.Channel
	Destination string
	Source      sendingsource.Source
}

// OptOut records by hand, now, that the destination opted out on the Channel from a sending
// source: on email Unsubscribe, on telegram the Channel stops' TelegramUnsubscribe, on sms their
// SMSUnsubscribe. The zero source is `everything` on telegram and sms, where a person stops all of
// the Workspace's messages. On email it has no default: `broadcasts` is too little for a caller who
// means all marketing and `everything` too much for one who means a newsletter, so the zero source
// is refused (validation.ErrSendingSourceInvalid) and nothing is recorded. Idempotent.
func (u *UseCase) OptOut(ctx context.Context, s *ent.Scoped, in OptOutInput) (*ent.Unsubscribe, error) {
	hand := channelstop.HandStop{
		Destination: in.Destination, Source: cmp.Or(in.Source, sendingsource.Everything()), Via: events.UnsubscribedByManual,
	}
	switch in.Channel {
	case channels.Telegram:
		return u.stops.TelegramUnsubscribe(ctx, s, hand)
	case channels.SMS:
		return u.stops.SMSUnsubscribe(ctx, s, hand)
	case channels.Email:
	}
	return u.Unsubscribe(ctx, s, in.Destination, in.Source)
}

// Unsubscribe records by hand, now, an opt-out of an email address from a sending source (OptOut on
// email), with the same effects as the unsubscribe link (RecordLink): the Channel stops' email
// effects (StopEmailByHand, which attributes the event to the Contact whose address it is) and the
// automation exit, atomically and idempotently. The address is checked first, then the source.
func (u *UseCase) Unsubscribe(ctx context.Context, s *ent.Scoped, destination string, source sendingsource.Source) (*ent.Unsubscribe, error) {
	dest, err := unsubscribes.Destination(channels.Email, destination)
	if err != nil {
		return nil, err
	}
	if err := u.checkSource(ctx, s, source); err != nil {
		return nil, err
	}
	if err := u.unsubscribeChecked(ctx, s, dest, source); err != nil {
		return nil, err
	}
	return u.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channels.Email, Destination: dest, Source: source})
}

// unsubscribeChecked records Unsubscribe's opt-out of dest, an address in its stored form, from a
// source its caller has checked.
func (u *UseCase) unsubscribeChecked(ctx context.Context, s *ent.Scoped, dest string, source sendingsource.Source) error {
	return u.unsubscribeVia(ctx, s, dest, source, events.UnsubscribedByManual)
}

// unsubscribeVia is unsubscribeChecked for an opt-out made the way via names (one of
// events.UnsubscribedBy*).
func (u *UseCase) unsubscribeVia(ctx context.Context, s *ent.Scoped, dest string, source sendingsource.Source, via string) error {
	target := linktarget.Unsubscribe{Channel: channels.Email, Source: source, Destination: dest, WorkspaceID: s.WorkspaceID()}
	return u.record(ctx, s, target, stop{via: via, at: u.now(), byHand: true})
}

// checkSource holds an Automation's source to an Automation of the Workspace, archived or not
// (ErrUnknownAutomation), a Topic's to a Topic of the Workspace, archived or not (ErrUnknownTopic: an
// opt-out of an archived Topic goes on stopping, ADR 0276), and refuses the zero Source
// (validation.ErrSendingSourceInvalid): the Automations are above the opt-outs' context, so the use
// case asks them.
func (u *UseCase) checkSource(ctx context.Context, s *ent.Scoped, source sendingsource.Source) error {
	if err := validation.RequireSendingSource(source); err != nil {
		return err
	}
	if automationID, isAutomation := source.AutomationID(); isAutomation {
		found, err := u.automations.ByIDs(ctx, s, []int64{automationID})
		if err != nil {
			return err
		}
		if _, ok := found[automationID]; !ok {
			return ErrUnknownAutomation
		}
	}
	if topicID, isTopic := source.TopicID(); isTopic {
		found, err := u.topics.ByIDs(ctx, s, []int64{topicID})
		if err != nil {
			return err
		}
		if _, ok := found[topicID]; !ok {
			return ErrUnknownTopic
		}
	}
	return nil
}
