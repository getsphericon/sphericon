package channelstop

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// ErrSMSSource refuses a hand-recorded SMS opt-out of a narrower source: it is Channel-wide.
var ErrSMSSource = validation.RefuseField(fieldname.SendingSource, "consent: an sms opt-out is for everything", i18n.ErrorsSendingSourceSms)

// ErrWhatsAppOptOut refuses a hand-recorded WhatsApp opt-out: none is recorded yet.
var ErrWhatsAppOptOut = validation.RefuseField(fieldname.Channel, "consent: no whatsapp opt-out is recorded yet", i18n.ErrorsOptOutChannel)

// stopSMS records the Channel-wide opt-out of a phone number in E.164 (scope `everything`, Channel
// `sms`): no text of the Workspace goes to it, whichever sender, Broadcast or Automation (ADR 0077).
// Like an opt-out of everything on email it deletes the number's SMS Confirmation, so stale consent
// never reactivates: only a new Confirmation (the START that lifts the opt-out) makes the number
// reachable again; the sms.confirmed Event stays as proof. It returns the id of the opt-out it
// wrote, 0 when the number had one already: that changes nothing, and keeps the way it first
// stopped. via is how the person stopped, which the Contact card shows, and at when: a stop older
// than the number's opt-out state is superseded and changes nothing (ADR 0154). Run it inside the
// transaction s is bound to.
func (m *Module) stopSMS(ctx context.Context, s *ent.Scoped, number string, via unsubscribevia.Via, at consentorder.Occurrence) (unsubscribes.Change, error) {
	change, err := m.unsubs.AddSMS(ctx, s, unsubscribes.AddSMSInput{Number: number, Via: via, At: at})
	if err != nil || change.ID == 0 {
		return change, err
	}
	if err := m.confirmations.Withdraw(ctx, s, confirmations.WithdrawInput{Channel: channels.SMS, Destination: number, At: at}); err != nil {
		return unsubscribes.Change{}, fmt.Errorf("drop confirmation: %w", err)
	}
	return change, nil
}

// smsStop is a number's stop as the module applies it, whether the channel observed it (the
// sendingevents.SmsStopObserved its subscriber reacts to) or a person recorded it by hand
// (SMSUnsubscribe): the number, how the person stopped, the text whose link they followed and
// whom it was sent to, and when.
type smsStop struct {
	Phone, Via, DedupID                                     string
	OutboundMessageID, ContactID, BroadcastID, AutomationID int64
	At                                                      time.Time
}

// recordSMSStop applies a stop of an SMS number in the order it occurred (ADR 0154): one older than
// the consent standing changes nothing and is recorded as contact.consent_superseded; a new one
// records the opt-out, the Contact's sms.unsubscribed and, for a link of a text, the Broadcast's or
// Automation's count. Run it inside the transaction s is bound to.
func (m *Module) recordSMSStop(ctx context.Context, s *ent.Scoped, stop smsStop) error {
	number, err := unsubscribes.SMSNumber(stop.Phone)
	if err != nil {
		return err
	}
	via, err := viaOf(stop.Via)
	if err != nil {
		return err
	}
	change, err := m.stopSMS(ctx, s, number, via, consentorder.At(stop.At))
	if err != nil {
		return err
	}
	if change.Superseded {
		return m.superseded.Publish(ctx, s, consentstamps.Everything(channels.SMS, number), contactevents.ConsentSuperseded{
			Observation: events.ObservationStop, ObservedAt: stop.At, Via: stop.Via, DedupID: stop.DedupID,
		})
	}
	if change.ID == 0 {
		return nil
	}
	if err := m.bus.PublishIn(ctx, s, &contactevents.SmsOptOutRecorded{WorkspaceID: s.WorkspaceID(), Phone: stop.Phone, ObservedAt: stop.At}); err != nil {
		return err
	}
	// The public Event is the Contact's projection of the transition; the Broadcast's count
	// follows the internal fact below alone, so it counts the opt-out once.
	if err := m.publishSMSUnsubscribed(ctx, s, stop, number, change.ID); err != nil {
		return err
	}
	if attributesSMSStop(stop) {
		return m.bus.PublishIn(ctx, s, &contactevents.MessageUnsubscribed{WorkspaceID: s.WorkspaceID(), OutboundMessageID: stop.OutboundMessageID, ObservedAt: stop.At})
	}
	return nil
}

// publishSMSUnsubscribed records sms.unsubscribed for the Contact whose phone the number is (a
// number is one Contact's at most in a Workspace); a number no Contact has gets none. The Event is
// keyed by the opt-out it reports: a new stop after a START is a new Event. Only a person following
// the unsubscribe link of a text they received names its Broadcast or Automation (ADR 0115), and
// only on the Event of the Contact the text was sent to: a number that has moved to another Contact
// since records that Contact's opt-out, naming none. A STOP, a refused send or an opt-out by hand
// names none either.
func (m *Module) publishSMSUnsubscribed(ctx context.Context, s *ent.Scoped, stop smsStop, number string, optOutID int64) error {
	c, err := contactlock.New().Reference(ctx, s, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the number's contact: %w", err)
	}
	e := &contactevents.SmsUnsubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: number,
		Via: stop.Via, DedupID: fmt.Sprintf("opt-out:%d", optOutID),
	}
	if attributesSMSStop(stop) && stop.ContactID == c.ID {
		e.BroadcastID, e.AutomationID = stop.BroadcastID, stop.AutomationID
	}
	return m.bus.PublishIn(ctx, s, e)
}

// attributesSMSStop reports whether the stop is a person's action on a text they received: only
// that attributes the opt-out to the text's Broadcast or Automation (ADR 0115).
func attributesSMSStop(stop smsStop) bool {
	return stop.Via == events.UnsubscribedByLink && stop.OutboundMessageID != 0
}

// HandStop is an opt-out of a Destination that reached the Workspace by another route than its
// Channel (an email, a call, another platform): recorded by hand through the app or the API
// (events.UnsubscribedByManual), or brought by an import (events.UnsubscribedByImported, ADR 0138).
type HandStop struct {
	Destination string
	Source      sendingsource.Source
	// Via is how the opt-out was made: one of events.UnsubscribedByManual and
	// events.UnsubscribedByImported.
	Via string
	// At is when the person stopped (ADR 0154); the zero time is now, by the module's clock.
	At time.Time
}

// occurredAt is At, or now() for the zero time.
func (h HandStop) occurredAt(now func() time.Time) time.Time {
	if h.At.IsZero() {
		return now()
	}
	return h.At
}

// AcceptsHand reports whether an opt-out of source on channel may reach the Workspace by another
// route, made the way via names (HandStop): of `everything` on every Channel; of `broadcasts` on email, and
// on Telegram from an import, which keeps the scope a link recorded in the Workspace it came from
// (ADR 0138); of a Topic on email only (ADR 0276; on Telegram a Topic is left by the link or the
// button of a message sent under it, never by hand); never narrower on sms, where a person stops
// every text.
func AcceptsHand(channel channels.Channel, source sendingsource.Source, via string) bool {
	if _, isTopic := source.TopicID(); isTopic {
		return channel == channels.Email
	}
	switch source {
	case sendingsource.Everything():
		return true
	case sendingsource.Broadcasts():
		switch channel {
		case channels.Email:
			return true
		case channels.Telegram:
			return via == events.UnsubscribedByImported
		case channels.SMS, channels.WhatsApp:
			return false
		}
	}
	return false
}

// Unsubscribe records an opt-out that reached the Workspace by another route on channel
// (EmailUnsubscribe, SMSUnsubscribe, TelegramUnsubscribe).
func (m *Module) Unsubscribe(ctx context.Context, s *ent.Scoped, channel channels.Channel, in HandStop) (*ent.Unsubscribe, error) {
	switch channel {
	case channels.Email:
		return m.EmailUnsubscribe(ctx, s, in)
	case channels.SMS:
		return m.SMSUnsubscribe(ctx, s, in)
	case channels.Telegram:
		return m.TelegramUnsubscribe(ctx, s, in)
	case channels.WhatsApp:
		return nil, ErrWhatsAppOptOut
	}
	return nil, fmt.Errorf("channelstop: no opt-out on channel %q", channel)
}

// SMSUnsubscribe records an SMS opt-out that reached the Workspace by another route: the number
// gets no more texts, whichever sender. Such an opt-out is Channel-wide, so only the `everything`
// source is accepted. Idempotent. The stop is the module's own fact: it is applied here, as the
// Telegram twin's is, and publishes the Contact's events, not the channel's observation.
func (m *Module) SMSUnsubscribe(ctx context.Context, s *ent.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	number, err := unsubscribes.SMSNumber(in.Destination)
	if err != nil {
		return nil, err
	}
	if !AcceptsHand(channels.SMS, in.Source, in.Via) {
		return nil, ErrSMSSource
	}
	stop := smsStop{Phone: number, Via: in.Via, At: in.occurredAt(m.now)}
	if err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.recordSMSStop(ctx, ts, stop)
	}); err != nil {
		return nil, err
	}
	return m.unsubs.SMSOptOut(ctx, s, number)
}
