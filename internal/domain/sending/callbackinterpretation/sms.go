package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// sms reads the texts people send an SMS Integration's sender (ADR 0254, ADR 0077). A text the
// provider itself took as an opt-out is one, whatever it says. The sender's
// number is read in E.164 (ADR 0075), with the country the provider says it is in. A text that is
// exactly a STOP keyword is the number's Channel-wide opt-out, from any number, a Contact's or not;
// one that is exactly START or UNSTOP lifts it and records the number's consent. Any other text from
// a number a Contact has is recorded as sms.received on that Contact. A number no Contact has, or
// one that is no phone number, records nothing else and creates no Contact. sphericon answers none
// of them: a STOP's or a START's confirmation is the provider's auto-reply.
//
// It also reads the delivery reports of the texts sent through the Integration (ADR 0079).
type sms struct {
	ignore

	messages *outboundmessages.Messages
}

// NoticeLockKeys locks the number of the message the report is about, which a report need not
// name: it sets it as n's Destination, empty when no message has the report's id, and then there is
// nothing to lock.
func (t sms) NoticeLockKeys(ctx context.Context, s *scoped.Scoped, integrationID int64, n *inboundfacts.DeliveryNotice) ([]int64, error) {
	destination, err := t.messages.FindPhoneMessageDestination(ctx, s, outboundmessages.FindPhoneMessageInput{
		Channel: channels.SMS, IntegrationID: integrationID, ProviderMessageID: n.MessageID,
	})
	if err != nil {
		return nil, err
	}
	n.Destination = destination
	if destination == "" {
		return nil, nil
	}
	return []int64{suppressions.DestinationLockKey(s, channels.SMS, destination)}, nil
}

// DeliveryNotices records each report by itself.
func (t sms) DeliveryNotices(ctx context.Context, tx Tx, notices []inboundfacts.DeliveryNotice) error {
	for i := range notices {
		if err := t.deliveryNotice(ctx, tx, notices[i]); err != nil {
			return err
		}
	}
	return nil
}

// deliveryNotice records a carrier's final observation. Only the first valid final
// report can change the Outbound message or its Suppression and Hold state.
func (t sms) deliveryNotice(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice) error {
	if n.TestSend {
		return nil
	}
	result, action := outboundmessages.ResultDelivered, systemevent.MessageDelivered
	switch n.Kind {
	case inboundfacts.Delivery:
	case inboundfacts.Undelivered:
		result, action = outboundmessages.ResultUndelivered, systemevent.MessageUndelivered
	default:
		return nil
	}
	code := lo.Ternary(result == outboundmessages.ResultUndelivered, n.ErrorCode, "")
	// The provider's adapter says what the error code means; the code itself is only recorded.
	refusal := n.SMSRefusal
	observedAt := occurred(tx, n.ObservedAt)
	ev := &sendingevents.MessageDelivery{
		Action: action, Channel: channels.SMS, WorkspaceID: tx.Scoped.WorkspaceID(),
		IntegrationID: tx.Integration.ID, ErrorCode: code, DedupID: tx.DedupKey(n.ID), ObservedAt: observedAt,
	}
	if result == outboundmessages.ResultUndelivered {
		switch refusal {
		case smsrefusal.Content, smsrefusal.DeadNumber:
			ev.Reason = string(refusal)
		default:
			ev.Reason = "unknown"
		}
	}
	msg, err := t.messages.FindPhoneMessage(ctx, tx.Scoped, outboundmessages.FindPhoneMessageInput{
		Channel: channels.SMS, IntegrationID: tx.Integration.ID, ProviderMessageID: n.MessageID,
	})
	if err != nil {
		return err
	}
	// A match that committed after the Destination-lock lookup belongs to the late recheck.
	if msg == nil || msg.Destination != n.Destination {
		if n.MessageID != "" && tx.attempt < len(LateNoticeDelays) {
			n.ObservedAt = observedAt
			return tx.deferNotice(ctx, n)
		}
		return tx.publish(ctx, ev)
	}
	err = t.messages.StampFinal(ctx, tx.Scoped, msg.ID, outboundmessages.StampFinalInput{
		Result: result, Code: code, At: observedAt, ContentRefused: refusal == smsrefusal.Content,
	})
	won := err == nil
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return err
	}
	if won && refusal == smsrefusal.Content && msg.BroadcastID != nil {
		if err := tx.publish(ctx, &sendingevents.SmsBroadcastContentChanged{WorkspaceID: tx.Scoped.WorkspaceID(), BroadcastID: *msg.BroadcastID, ObservedAt: observedAt}); err != nil {
			return err
		}
	}
	// Distinct reports stay visible. Only the winning final transition can trigger a reaction.
	ev.ReactionSuppressed = !won
	ev.OutboundMessageID = msg.ID
	ev.ProviderMessageID = lo.FromPtr(msg.ProviderMessageID)
	ev.AutomationStep, ev.EnrollmentID = outboundmessages.SentStep(msg), lo.FromPtr(msg.AutomationRunID)
	ev.BroadcastID, ev.AutomationID = lo.FromPtr(msg.BroadcastID), lo.FromPtr(msg.AutomationID)
	ev.Surface, ev.SendingSource = outboundmessages.SurfaceOf(msg.Kind), lo.FromPtr(msg.SendingSource)
	if msg.ContactID == nil {
		return tx.publish(ctx, ev)
	}
	if won && refusal == smsrefusal.DeadNumber {
		err := tx.publish(ctx, &sendingevents.SmsDestinationUnreachable{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: msg.Destination, ContactID: *msg.ContactID,
			DedupID: tx.DedupKey(n.ID), ObservedAt: observedAt,
		})
		if err != nil {
			return err
		}
	}
	c, err := tx.Scoped.Contact().Get(ctx, *msg.ContactID)
	if err != nil {
		return fmt.Errorf("ingest: the contact of sms message %d: %w", msg.ID, err)
	}
	ev.ContactID, ev.Email, ev.Destination = c.ID, lo.FromPtr(c.Email).String(), msg.Destination
	return tx.publish(ctx, ev)
}

// InboundMessage reads a text for what it means: a stop, a start, or a reply.
func (sms) InboundMessage(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	number, ok := senderNumber(m.Destination, m.Country)
	if !ok {
		return nil
	}
	switch {
	case m.OptedOut || channelstop.IsStopKeyword(m.Text):
		return tx.publish(ctx, &sendingevents.SmsStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, Via: events.UnsubscribedByKeyword,
			DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	case channelstop.IsStartKeyword(m.Text):
		return tx.publish(ctx, &sendingevents.SmsStartObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	}
	c, err := contactlock.New().Reference(ctx, tx.Scoped, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup contact by phone: %w", err)
	}
	return tx.publish(ctx, &sendingevents.SmsReceived{
		WorkspaceID: tx.Scoped.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: number,
		IntegrationID: tx.Integration.ID, Text: events.ReceivedText(m.Text), DedupID: tx.DedupKey(m.ID),
	})
}

// senderNumber is the number a text came from, in E.164: a number written without its country code
// is read with country, the one the provider says the sender is in. A sender that is no number (an
// alphanumeric one) is nobody's phone.
func senderNumber(from, country string) (string, bool) {
	number, err := phone.Normalize(from, country)
	return number, err == nil
}
