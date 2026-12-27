package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// whatsApp reads what a WhatsApp number's callbacks report (ADR 0077, ADR 0079): the statuses of
// the messages sent through the Integration. A status is keyed by Meta's message id and status, so
// a redelivery records nothing. A refusal that says the person stopped the business's marketing is
// their opt-out, whether or not the message it is about is known.
type whatsApp struct {
	ignore

	integ *integrations.Ingest
	out   *outboundmessages.Module
}

// NoticeLockKeys locks the number of the message the report is about, or the number Meta names
// when no message has the report's id.
func (t whatsApp) NoticeLockKeys(ctx context.Context, s *ent.Scoped, integrationID int64, n *inboundfacts.DeliveryNotice) ([]int64, error) {
	destination, err := t.out.FindPhoneMessageDestination(ctx, s, outboundmessages.FindPhoneMessageInput{
		Channel: channels.WhatsApp, IntegrationID: integrationID, ProviderMessageID: n.MessageID,
	})
	if err != nil {
		return nil, err
	}
	if destination == "" {
		number, ok := senderNumber(n.Destination, "")
		if !ok {
			return nil, nil
		}
		destination = number
	}
	n.Destination = destination
	return []int64{suppressions.DestinationLockKey(s, channels.WhatsApp, destination)}, nil
}

// DeliveryNotices records each status by itself.
func (t whatsApp) DeliveryNotices(ctx context.Context, tx Tx, notices []inboundfacts.DeliveryNotice) error {
	for i := range notices {
		if err := t.deliveryNotice(ctx, tx, notices[i]); err != nil {
			return err
		}
	}
	return nil
}

func (t whatsApp) deliveryNotice(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice) error {
	observedAt := occurred(tx, n.ObservedAt)
	// The number is the one Meta named or the message's, at the first reading: a deferred notice
	// keeps none.
	if messaging.WhatsAppRefusal(n.WhatsAppRefusal) == messaging.WhatsAppRefusedMarketingStopped && n.Destination != "" && tx.attempt == 0 {
		err := tx.Pub.Publish(ctx, &sendingevents.WhatsAppStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: n.Destination, Via: events.UnsubscribedByRefusedSend,
			DedupID: tx.DedupKey(n.ID), ObservedAt: observedAt,
		})
		if err != nil {
			return err
		}
	}
	msg, err := t.out.FindPhoneMessage(ctx, tx.Scoped, outboundmessages.FindPhoneMessageInput{
		Channel: channels.WhatsApp, IntegrationID: tx.Integration.ID, ProviderMessageID: n.MessageID,
	})
	if err != nil {
		return err
	}
	// The status can come before the send's transaction records the message's id.
	if msg == nil && n.MessageID != "" && tx.attempt < len(LateNoticeDelays) {
		n.ObservedAt = observedAt
		return tx.deferNotice(ctx, n)
	}
	switch n.Kind {
	case inboundfacts.Read:
		return t.read(ctx, tx, n, msg)
	case inboundfacts.Delivery:
		return t.final(ctx, tx, n, msg, outboundmessages.ResultDelivered, systemevent.MessageDelivered)
	case inboundfacts.Undelivered:
		return t.final(ctx, tx, n, msg, outboundmessages.ResultUndelivered, systemevent.MessageUndelivered)
	case inboundfacts.Bounce, inboundfacts.Complaint, inboundfacts.Delay, inboundfacts.Drop:
	}
	return nil
}

// final records a delivered or an undelivered status. Only the first of them stamps the message,
// starts a reaction and, for a refusal of the account or of the number, holds it: a redelivered
// status holds nothing anew after a person has saved the settings again.
func (t whatsApp) final(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice, msg *ent.OutboundMessage, result outboundmessages.DeliveryResult, action string) error {
	code := lo.Ternary(result == outboundmessages.ResultUndelivered, n.ErrorCode, "")
	observedAt := occurred(tx, n.ObservedAt)
	ev := &sendingevents.MessageDelivery{
		Action: action, Channel: channels.WhatsApp, WorkspaceID: tx.Scoped.WorkspaceID(),
		IntegrationID: tx.Integration.ID, ErrorCode: code, DedupID: tx.DedupKey(n.ID), ObservedAt: observedAt,
	}
	if msg == nil {
		return tx.Pub.Publish(ctx, ev)
	}
	err := t.out.StampFinal(ctx, tx.Scoped, msg.ID, outboundmessages.StampFinalInput{Result: result, Code: code, At: observedAt})
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return err
	}
	ev.ReactionSuppressed = err != nil
	if err == nil && n.WhatsAppRefusal != "" {
		// The hook reads its Integration without what the hold judges by: the provider states.
		integ, err := t.integ.Get(ctx, tx.Scoped, tx.Integration.ID)
		if err != nil {
			return err
		}
		if err := t.out.HoldRefusedWhatsApp(ctx, tx.Scoped, integ, messaging.WhatsAppRefusal(n.WhatsAppRefusal)); err != nil {
			return err
		}
	}
	ev.OutboundMessageID = msg.ID
	ev.ProviderMessageID = lo.FromPtr(msg.ProviderMessageID)
	ev.AutomationStep, ev.EnrollmentID = outboundmessages.SentStep(msg), lo.FromPtr(msg.AutomationRunID)
	ev.BroadcastID, ev.AutomationID = lo.FromPtr(msg.BroadcastID), lo.FromPtr(msg.AutomationID)
	ev.Surface, ev.SendingSource = outboundmessages.SurfaceOf(msg.Kind), lo.FromPtr(msg.SendingSource)
	if msg.ContactID == nil {
		return tx.Pub.Publish(ctx, ev)
	}
	c, err := tx.Scoped.Contact().Get(ctx, *msg.ContactID)
	if err != nil {
		return fmt.Errorf("ingest: the contact of whatsapp message %d: %w", msg.ID, err)
	}
	ev.ContactID, ev.Email, ev.Destination = c.ID, lo.FromPtr(c.Email).String(), msg.Destination
	return tx.Pub.Publish(ctx, ev)
}

// read stamps the message read and records whatsapp.read, once: a read of a message sphericon does
// not know records nothing.
func (t whatsApp) read(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice, msg *ent.OutboundMessage) error {
	if msg == nil {
		return nil
	}
	observedAt := occurred(tx, n.ObservedAt)
	first, err := t.out.StampRead(ctx, tx.Scoped, msg.ID, observedAt)
	if err != nil || !first {
		return err
	}
	ev := &sendingevents.WhatsAppRead{
		WorkspaceID: tx.Scoped.WorkspaceID(), IntegrationID: tx.Integration.ID, OutboundMessageID: msg.ID,
		ProviderMessageID: lo.FromPtr(msg.ProviderMessageID), Surface: outboundmessages.SurfaceOf(msg.Kind),
		SendingSource: lo.FromPtr(msg.SendingSource), BroadcastID: lo.FromPtr(msg.BroadcastID),
		AutomationID: lo.FromPtr(msg.AutomationID), AutomationStep: outboundmessages.SentStep(msg),
		EnrollmentID: lo.FromPtr(msg.AutomationRunID), ObservedAt: observedAt, DedupID: tx.DedupKey(n.ID),
	}
	if msg.ContactID != nil {
		c, err := tx.Scoped.Contact().Get(ctx, *msg.ContactID)
		if err != nil {
			return fmt.Errorf("ingest: the contact of whatsapp message %d: %w", msg.ID, err)
		}
		ev.ContactID, ev.Email, ev.Destination = c.ID, lo.FromPtr(c.Email).String(), msg.Destination
	}
	return tx.Pub.Publish(ctx, ev)
}

// InboundMessage reads what a person sent to the number: a stop, a start, or a reply. A stop and a
// start are recorded on the number, known or not; a reply is recorded for the Contact whose phone
// it is, and nothing is created for an unknown sender.
func (whatsApp) InboundMessage(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	number, ok := senderNumber(m.Destination, "")
	if !ok {
		return nil
	}
	// A choice made in WhatsApp's own control (the marketing stop and resume) comes with no text.
	switch m.MarketingPreference {
	case inboundfacts.MarketingStop:
		return tx.Pub.Publish(ctx, &sendingevents.WhatsAppStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, Via: events.UnsubscribedByButton,
			DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	case inboundfacts.MarketingResume:
		return tx.Pub.Publish(ctx, &sendingevents.WhatsAppResumeObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	}
	via := ""
	switch {
	case channelstop.IsStopKeyword(m.Text):
		via = events.UnsubscribedByKeyword
	// A tapped button carries a payload; a typed text has none.
	case m.Payload != "" && channelstop.IsOptOutButton(m.Text):
		via = events.UnsubscribedByButton
	case channelstop.IsStartKeyword(m.Text):
		return tx.Pub.Publish(ctx, &sendingevents.WhatsAppStartObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	}
	if via != "" {
		return tx.Pub.Publish(ctx, &sendingevents.WhatsAppStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: number, Via: via,
			DedupID: tx.DedupKey(m.ID), ObservedAt: occurred(tx, m.OccurredAt),
		})
	}
	c, err := contactlock.New().Reference(ctx, tx.Scoped, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup contact by phone: %w", err)
	}
	return tx.Pub.Publish(ctx, &sendingevents.WhatsAppReceived{
		WorkspaceID: tx.Scoped.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: number,
		IntegrationID: tx.Integration.ID, Text: events.ReceivedText(m.Text), DedupID: tx.DedupKey(m.ID),
	})
}
