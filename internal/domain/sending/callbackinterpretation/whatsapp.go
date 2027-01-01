package callbackinterpretation

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/whatsappkeys"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

// whatsApp reads what a WhatsApp number's callbacks report (ADR 0077, ADR 0079): the statuses of
// the messages sent through the Integration. A status is keyed by Meta's message id and status, so
// a redelivery records nothing. A refusal that says the person stopped the business's marketing is
// their opt-out, whether or not the message it is about is known.
type whatsApp struct {
	ignore

	integ    *integrations.Ingest
	out      *outboundmessages.Module
	messages *outboundmessages.Messages
	keys     *whatsappkeys.Module
	// chats uses up the Start token a START carries, and people takes the number it came from.
	chats  *bindings.Chats
	people *contacts.Module
}

// The WhatsApp user id is the number's second key (ADR 0155): it is learned from every webhook that
// carries both, and what comes with the id alone is read for the number it stands for, or waits.
//
// NoticeLockKeys locks the number of the message the report is about, or the number Meta names
// when no message has the report's id.
func (t whatsApp) NoticeLockKeys(ctx context.Context, s *scoped.Scoped, integrationID int64, n *inboundfacts.DeliveryNotice) ([]int64, error) {
	destination, err := t.messages.FindPhoneMessageDestination(ctx, s, outboundmessages.FindPhoneMessageInput{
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
	msg, err := t.messages.FindPhoneMessage(ctx, tx.Scoped, outboundmessages.FindPhoneMessageInput{
		Channel: channels.WhatsApp, IntegrationID: tx.Integration.ID, ProviderMessageID: n.MessageID,
	})
	if err != nil {
		return err
	}
	// The number is the one Meta named or the message's, at the first reading: a deferred notice
	// keeps none.
	if messaging.WhatsAppRefusal(n.WhatsAppRefusal) == messaging.WhatsAppRefusedMarketingStopped && n.Destination != "" && tx.attempt == 0 {
		err := tx.publish(ctx, &sendingevents.WhatsAppStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: n.Destination, Via: events.UnsubscribedByRefusedSend,
			DedupID: tx.DedupKey(n.ID), ObservedAt: deliverynotice.StoppedAt(observedAt, handedOver(msg)),
		})
		if err != nil {
			return err
		}
	}
	// The status can come before the send's transaction records the message's id.
	if msg == nil && n.MessageID != "" && tx.attempt < len(LateNoticeDelays) {
		n.ObservedAt = observedAt
		return tx.deferNotice(ctx, n)
	}
	// Only a status of a message the app still knows by its number teaches the key: a report that
	// comes after an Erasure must not bring the number back. A failed one names no user id.
	if n.UserID != "" && msg != nil && msg.Destination != "" && n.Kind != inboundfacts.Undelivered {
		if err := t.learn(ctx, tx, n.UserID, msg.Destination); err != nil {
			return err
		}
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

// handedOver is when msg was handed to the Provider, nil for a message the app does not know.
func handedOver(msg *ent.OutboundMessage) *time.Time {
	if msg == nil {
		return nil
	}
	return cmp.Or(msg.SentAt, msg.HandedOverAt)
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
		return tx.publish(ctx, ev)
	}
	err := t.messages.StampFinal(ctx, tx.Scoped, msg.ID, outboundmessages.StampFinalInput{Result: result, Code: code, At: observedAt})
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
		if refused, ok := outboundmessages.RefusedTemplate(msg, messaging.WhatsAppRefusal(n.WhatsAppRefusal)); ok {
			refused.RefusedAt = tx.Now
			if err := tx.publish(ctx, refused); err != nil {
				return err
			}
		}
	}
	ev.OutboundMessageID = msg.ID
	ev.ProviderMessageID = lo.FromPtr(msg.ProviderMessageID)
	ev.AutomationStep, ev.EnrollmentID = outboundmessages.SentStep(msg), lo.FromPtr(msg.AutomationRunID)
	ev.BroadcastID, ev.AutomationID = lo.FromPtr(msg.BroadcastID), lo.FromPtr(msg.AutomationID)
	ev.Surface, ev.SendingSource = outboundmessages.SurfaceOf(msg.Kind), lo.FromPtr(msg.SendingSource)
	if msg.ContactID == nil {
		return tx.publish(ctx, ev)
	}
	c, err := tx.Scoped.Contact().Get(ctx, *msg.ContactID)
	if err != nil {
		return fmt.Errorf("ingest: the contact of whatsapp message %d: %w", msg.ID, err)
	}
	ev.ContactID, ev.Email, ev.Destination = c.ID, lo.FromPtr(c.Email).String(), msg.Destination
	return tx.publish(ctx, ev)
}

// read stamps the message read and records whatsapp.read, once: a read of a message sphericon does
// not know records nothing.
func (t whatsApp) read(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice, msg *ent.OutboundMessage) error {
	if msg == nil {
		return nil
	}
	observedAt := occurred(tx, n.ObservedAt)
	first, err := t.messages.StampRead(ctx, tx.Scoped, msg.ID, observedAt)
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
	return tx.publish(ctx, ev)
}

// InboundMessage reads what a person sent to the number: a stop, a start, or a reply. A stop and a
// start are recorded on the number, known or not; a reply is recorded for the Contact whose phone
// it is, and nothing is created for an unknown sender. A message without its number is read for the
// number its user id stands for; where none is known, a stop or a start waits under the id and a
// reply binds to nobody.
func (t whatsApp) InboundMessage(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	if m.IdentityChange != nil {
		return t.identityChange(ctx, tx, m)
	}
	number, numbered := senderNumber(m.Destination, "")
	if m.Destination != "" && !numbered {
		return nil
	}
	observed, observes := observationOf(tx, m)
	switch {
	case numbered && m.UserID != "":
		if err := t.learn(ctx, tx, m.UserID, number); err != nil {
			return err
		}
	case !numbered:
		var waits *whatsappobservation.Waiting
		if observes {
			waits = &observed
		}
		known, err := t.destinationOf(ctx, tx, m.UserID, waits)
		if err != nil || known == "" {
			return err
		}
		number = known
		// The number of a known person was withheld: the portfolio's contact book is off.
		if !phone.IsHash(number) {
			if err := t.integ.RecordNumberlessMessage(ctx, tx.Scoped, tx.Integration.ID, tx.Now); err != nil {
				return err
			}
		}
	}
	if observes {
		// The number a Start token gives is given first, so that the START's Confirmation names
		// its Contact.
		if err := t.startToken(ctx, tx, m.Text, number); err != nil {
			return err
		}
		return publishObservation(ctx, tx, number, observed)
	}
	if phone.IsHash(number) {
		return nil
	}
	c, err := contactlock.New().Reference(ctx, tx.Scoped, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup contact by phone: %w", err)
	}
	return tx.publish(ctx, &sendingevents.WhatsAppReceived{
		WorkspaceID: tx.Scoped.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: number,
		IntegrationID: tx.Integration.ID, Text: events.ReceivedText(m.Text), DedupID: tx.DedupKey(m.ID),
	})
}

// startToken reads a `START <token>` for its Start token (ADR 0088): a valid one is used up and the
// number goes to its Contact, unless another holds it. Every other token leaves a plain START, and
// the sender learns nothing of it. An erased person's number is a hash, which no Contact takes: the
// token stays unused.
func (t whatsApp) startToken(ctx context.Context, tx Tx, text, number string) error {
	token, ok := bindings.TextedStartToken(text)
	if !ok || phone.IsHash(number) {
		return nil
	}
	owner, err := t.chats.UseStartToken(ctx, tx.Scoped, tx.Integration.ID, token)
	if err != nil || owner == nil || owner.ContactID == nil {
		return err
	}
	return t.people.GivePhone(ctx, tx.Scoped, *owner.ContactID, number)
}

// observationOf is the Consent observation a message is, if it is one: a choice made in WhatsApp's
// own control (the marketing stop and resume, which come with no text), a STOP, the opt-out button
// or a START.
func observationOf(tx Tx, m inboundfacts.InboundMessage) (whatsappobservation.Waiting, bool) {
	o := whatsappobservation.Waiting{At: occurred(tx, m.OccurredAt), DedupID: tx.DedupKey(m.ID)}
	switch m.MarketingPreference {
	case inboundfacts.MarketingStop:
		o.Kind, o.Via = whatsappobservation.Stop, events.UnsubscribedByButton
		return o, true
	case inboundfacts.MarketingResume:
		o.Kind = whatsappobservation.Resume
		return o, true
	}
	switch {
	case channelstop.IsStopKeyword(m.Text):
		o.Kind, o.Via = whatsappobservation.Stop, events.UnsubscribedByKeyword
	// A tapped button carries a payload; a typed text has none.
	case m.Payload != "" && channelstop.IsOptOutButton(m.Text):
		o.Kind, o.Via = whatsappobservation.Stop, events.UnsubscribedByButton
	case channelstop.IsStartKeyword(m.Text) || textsStartToken(m.Text):
		o.Kind = whatsappobservation.Start
	default:
		return whatsappobservation.Waiting{}, false
	}
	return o, true
}

// textsStartToken reports whether text is a START that carries a Start token, valid or not.
func textsStartToken(text string) bool {
	_, ok := bindings.TextedStartToken(text)
	return ok
}

// publishObservation has the observation applied to destination, at the time it occurred.
func publishObservation(ctx context.Context, tx Tx, destination string, o whatsappobservation.Waiting) error {
	switch o.Kind {
	case whatsappobservation.Stop:
		return tx.publish(ctx, &sendingevents.WhatsAppStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: destination, Via: o.Via, DedupID: o.DedupID, ObservedAt: o.At,
		})
	case whatsappobservation.Start:
		return tx.publish(ctx, &sendingevents.WhatsAppStartObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: destination, DedupID: o.DedupID, ObservedAt: o.At,
		})
	case whatsappobservation.Resume:
		return tx.publish(ctx, &sendingevents.WhatsAppResumeObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(), Phone: destination, DedupID: o.DedupID, ObservedAt: o.At,
		})
	}
	return fmt.Errorf("ingest: no whatsapp observation of kind %q", o.Kind)
}

// destinationOf is what userID stands for, "" where it is not known: then the observation, nil for a
// message that is none, waits.
func (t whatsApp) destinationOf(ctx context.Context, tx Tx, userID string, o *whatsappobservation.Waiting) (string, error) {
	switch {
	case userID == "":
		return "", nil
	case o != nil:
		return t.keys.Observe(ctx, tx.Scoped, userID, *o)
	}
	return t.keys.Destination(ctx, tx.Scoped, userID)
}

// learn keys userID to number and applies what waited for it, the person's own messages whatever taught
// the number.
func (t whatsApp) learn(ctx context.Context, tx Tx, userID, number string) error {
	due, err := t.keys.Learn(ctx, tx.Scoped, userID, number)
	if err != nil {
		return err
	}
	return apply(events.ByContact(ctx), tx, due)
}

func apply(ctx context.Context, tx Tx, due []whatsappkeys.Due) error {
	for i := range due {
		if err := publishObservation(ctx, tx, due[i].Destination, due[i].Observation); err != nil {
			return err
		}
	}
	return nil
}

// identityChange moves the person's key to their new identifiers and records
// whatsapp.number_changed on the Contact of the number they had. Consent stays with that number and
// Contact.phone is not changed (ADR 0155).
func (t whatsApp) identityChange(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	// The announcement names the old number and the new id, so neither is learned as a pair. A
	// number that cannot be read is one WhatsApp did not tell.
	old, ok := senderNumber(m.Destination, "")
	if !ok {
		old = ""
	}
	newNumber, ok := senderNumber(m.IdentityChange.NewDestination, "")
	if !ok {
		newNumber = ""
	}
	change, err := t.keys.Change(ctx, tx.Scoped, whatsappkeys.ChangeInput{
		PreviousUserID: m.IdentityChange.PreviousUserID, UserID: m.UserID, Number: old, NewNumber: newNumber,
	})
	if err != nil {
		return err
	}
	if err := apply(ctx, tx, change.Due); err != nil {
		return err
	}
	if change.Previous == "" || phone.IsHash(change.Previous) {
		return nil
	}
	c, err := contactlock.New().Reference(ctx, tx.Scoped, contact.Phone(change.Previous))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup contact by phone: %w", err)
	}
	return tx.publish(ctx, &contactevents.WhatsAppNumberChanged{
		WorkspaceID: tx.Scoped.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(),
		OldPhone: change.Previous, NewPhone: newNumber, ObservedAt: occurred(tx, m.OccurredAt), DedupID: tx.DedupKey(m.ID),
	})
}
