package unsubscriberecording

import (
	"cmp"
	"context"
	"fmt"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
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
	// Via is how the opt-out reached the Workspace, one of events.UnsubscribedBy*: `api` for an API
	// token's (ADR 0270), `manual` for the zero value.
	Via string
}

// ViaOf is how an opt-out recorded through /api reached the Workspace (ADR 0270), for OptOutInput.Via:
// `api` when an API token (the Workspace's or a Personal one) recorded it, `manual` when an Agent
// connection did, since an agent's call is not the customer's server mirroring a box the person cleared.
func ViaOf(agentConnection bool) string {
	if agentConnection {
		return events.UnsubscribedByManual
	}
	return events.UnsubscribedByAPI
}

// OptOut records by hand, now, that the destination opted out on the Channel from a sending
// source: on email Unsubscribe, on telegram the Channel stops' TelegramUnsubscribe, on sms their
// SMSUnsubscribe. The zero source is `everything` on telegram and sms, where a person stops all of
// the Workspace's messages. On email it has no default: `broadcasts` is too little for a caller who
// means all marketing and `everything` too much for one who means a newsletter, so the zero source
// is refused (validation.ErrSendingSourceInvalid) and nothing is recorded. Idempotent.
func (u *UseCase) OptOut(ctx context.Context, s *ent.Scoped, in OptOutInput) (*ent.Unsubscribe, error) {
	hand := channelstop.HandStop{
		Destination: in.Destination, Source: cmp.Or(in.Source, sendingsource.Everything()), Via: cmp.Or(in.Via, events.UnsubscribedByManual),
	}
	switch in.Channel {
	case channels.Telegram:
		return u.stops.TelegramUnsubscribe(ctx, s, hand)
	case channels.SMS:
		return u.stops.SMSUnsubscribe(ctx, s, hand)
	case channels.Email:
	}
	return u.unsubscribeAs(ctx, s, in.Destination, in.Source, cmp.Or(in.Via, events.UnsubscribedByManual))
}

// Unsubscribe records by hand, now, an opt-out of an email address from a sending source (OptOut on
// email), with the same effects as the unsubscribe link (RecordLink): the Channel stops' email
// effects (StopEmailByHand, which attributes the event to the Contact whose address it is),
// atomically and idempotently. The address is checked first, then the source.
func (u *UseCase) Unsubscribe(ctx context.Context, s *ent.Scoped, destination string, source sendingsource.Source) (*ent.Unsubscribe, error) {
	return u.unsubscribeAs(ctx, s, destination, source, events.UnsubscribedByManual)
}

// unsubscribeAs is Unsubscribe for an opt-out that reached the Workspace the way via says.
func (u *UseCase) unsubscribeAs(ctx context.Context, s *ent.Scoped, destination string, source sendingsource.Source, via string) (*ent.Unsubscribe, error) {
	dest, err := unsubscribes.Destination(channels.Email, destination)
	if err != nil {
		return nil, err
	}
	if err := u.checkSource(ctx, s, source); err != nil {
		return nil, err
	}
	if err := u.unsubscribeChecked(ctx, s, dest, source, via); err != nil {
		return nil, err
	}
	return u.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channels.Email, Destination: dest, Source: source})
}

// unsubscribeChecked records Unsubscribe's opt-out of dest, an address in its stored form, from a
// source its caller has checked, made the way via says.
func (u *UseCase) unsubscribeChecked(ctx context.Context, s *ent.Scoped, dest string, source sendingsource.Source, via string) error {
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

// LiftOptOut lifts, now, the email opt-out of the destination from the source, which an API token
// recorded (ADR 0270), and reports whether one was lifted: none standing is a success that lifted
// nothing and publishes nothing. An opt-out with any other `via` is refused with a
// unsubscribes.NotLiftableError. The zero source is `broadcasts` for a lift. The lift and its
// email.resubscribed, with the `via` `api`, are one transaction of s, with one `unsubscribe.lift` Audit entry
// naming the opt-out lifted and never its address. It enrolls nobody, counts no unsubscribe, lifts no
// Suppression and records no Confirmation. Idempotent.
func (u *UseCase) LiftOptOut(ctx context.Context, s *ent.Scoped, in OptOutInput) (bool, error) {
	source := cmp.Or(in.Source, sendingsource.Broadcasts())
	if err := u.checkSource(ctx, s, source); err != nil {
		return false, err
	}
	var lifted bool
	err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		at := u.now()
		result, err := u.unsubs.LiftRecorded(ctx, ts, unsubscribes.LiftInput{
			Channel: in.Channel, Destination: in.Destination, Source: source, At: consentstamps.At(at),
		})
		if err != nil || !result.Lifted {
			return err
		}
		lifted = true
		// The Contact whose address it is, else the one the opt-out named; a Contact gone by now
		// leaves the return with nobody to name.
		holder, err := u.locks.Reference(ctx, ts, contact.EmailEQ(emailaddress.Address(result.Destination)))
		contactID := result.ContactID
		switch {
		case err == nil:
			contactID = holder.ID
		case !ent.IsNotFound(err):
			return fmt.Errorf("find the address's contact: %w", err)
		}
		automationID, _ := source.AutomationID()
		topicID, _ := source.TopicID()
		diff := map[string]any{"channel": string(in.Channel), "sendingSource": string(source.Kind())}
		if automationID != 0 {
			diff["automationId"] = automationID
		}
		events.SetNonZero(diff, events.TopicIDProperty, topicID)
		if err := events.RecordAudit(ctx, pub, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(),
			Actor:       s.Actor(),
			Action:      events.ActionUnsubscribeLift,
			TargetType:  unsubscribe.Label,
			TargetID:    strconv.FormatInt(result.ID, 10),
			// Names what was lifted, never the address: the opt-out is keyed by it, and the Audit log keeps no
			// personal data (the Contact import's and export's entries hold counts and names only).
			Diff: diff,
		}); err != nil {
			return err
		}
		return pub.Publish(ctx, &contactevents.EmailResubscribed{
			WorkspaceID: ts.WorkspaceID(), ContactID: contactID, Email: result.Destination, Source: source.Kind(),
			AutomationID: automationID, TopicID: topicID, Via: events.ResubscribedViaAPI, ObservedAt: at,
		})
	})
	return lifted, err
}
