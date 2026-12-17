package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	sharedtwilio "github.com/getsphericon/integrations/twilio"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// sms reads the texts people send an SMS Integration's sender (ADR 0076, ADR 0077). The sender's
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

	out *outboundmessages.Module
}

// DeliveryNotice reads a final delivery report of a text: delivered, or undelivered with the
// provider's error code. It lands on the text the provider's id names among the Integration's, and
// moves it only forward: the first final report of a sent text stamps it and records sms.delivered
// or sms.undelivered, and any later one, a redelivery included, changes nothing. A report that names no
// text yet is read again shortly (deferNotice): it may have come before the send recorded the
// provider's id, and the provider does not post it again; one that never finds a text, a text we did
// not send, records nothing. An undelivered report saying the number reaches no handset suppresses the
// number like a hard bounce, as the same answer at send time does. A report of a text whose Contact
// was erased records nothing: Erasure dropped the provider's id the report names the text by.
func (t sms) DeliveryNotice(ctx context.Context, tx Tx, n inbound.DeliveryNotice) error {
	if n.TestSend {
		return nil
	}
	result, action := outboundmessages.ResultDelivered, systemevent.SmsDelivered
	switch n.Kind {
	case inbound.Delivery:
	case inbound.Undelivered:
		result, action = outboundmessages.ResultUndelivered, systemevent.SmsUndelivered
	case inbound.Bounce, inbound.Complaint, inbound.Delay, inbound.Drop:
		return nil // email's kinds: an adapter that names one on sms reports no final state
	}
	msg, err := t.out.FindSMSMessage(ctx, tx.Scoped, tx.Integration.ID, n.MessageID)
	if err != nil {
		return err
	}
	// A match that committed after the destination-lock lookup belongs to the late recheck.
	if msg == nil || msg.Destination != n.Destination {
		return tx.deferNotice(ctx, n)
	}
	code := lo.Ternary(result == outboundmessages.ResultUndelivered, n.ErrorCode, "")
	refusal := n.SMSRefusal
	if refusal == "" {
		refusal = smsReportRefusal(tx.Integration.Provider, code)
	}
	err = t.out.StampFinal(ctx, tx.Scoped, msg.ID, outboundmessages.StampFinalInput{
		Result: result, Code: code, At: tx.Now, ContentRefused: refusal == messaging.SMSRefusalContent,
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // the text has its final report already, or was never sent: this one records nothing
	}
	if err != nil {
		return err
	}
	if refusal == messaging.SMSRefusalContent && msg.BroadcastID != nil {
		if err := tx.Pub.Publish(ctx, &sendingevents.SmsBroadcastContentChanged{WorkspaceID: tx.Scoped.WorkspaceID(), BroadcastID: *msg.BroadcastID, ObservedAt: tx.Now}); err != nil {
			return err
		}
	}
	if msg.ContactID == nil {
		return nil
	}
	if refusal == messaging.SMSRefusalDeadNumber {
		err := tx.Pub.Publish(ctx, &sendingevents.SmsDestinationUnreachable{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: msg.Destination, ContactID: *msg.ContactID,
			DedupID: tx.DedupKey(n.ID), ObservedAt: tx.Now,
		})
		if err != nil {
			return err
		}
	}
	c, err := tx.Scoped.Contact().Get(ctx, *msg.ContactID)
	if err != nil {
		return fmt.Errorf("ingest: the contact of sms message %d: %w", msg.ID, err)
	}
	return tx.Pub.Publish(ctx, &sendingevents.SmsDelivery{
		Action: action, WorkspaceID: tx.Scoped.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(),
		IntegrationID: tx.Integration.ID, Destination: msg.Destination, ErrorCode: code,
		BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID), OutboundMessageID: msg.ID,
		Surface: string(msg.Kind), SendingSource: lo.FromPtr(msg.SendingSource), DedupID: tx.DedupKey(n.ID),
	})
}

// smsReportRefusal reads Twilio's error code the same way the adapter reads it at send time.
func smsReportRefusal(provider providers.Provider, code string) messaging.SMSRefusal {
	n, err := strconv.Atoi(code)
	if err != nil || provider != providers.Twilio {
		return ""
	}
	return reportRefusal(sharedtwilio.Failure(0, n))
}

// InboundMessage reads a text for what it means: a stop, a start, or a reply.
func (sms) InboundMessage(ctx context.Context, tx Tx, m inbound.InboundMessage) error {
	number, ok := senderNumber(m.Destination, m.Country)
	if !ok {
		return nil
	}
	switch {
	case channelstop.IsStopKeyword(m.Text):
		return tx.Pub.Publish(ctx, &sendingevents.SmsStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, Via: events.UnsubscribedByKeyword,
			DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	case channelstop.IsStartKeyword(m.Text):
		return tx.Pub.Publish(ctx, &sendingevents.SmsStartObserved{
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
	return tx.Pub.Publish(ctx, &sendingevents.SmsReceived{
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
