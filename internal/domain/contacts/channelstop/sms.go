package channelstop

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// ErrSMSSource refuses a hand-recorded SMS opt-out of a narrower source: it is Channel-wide.
var ErrSMSSource = validation.RefuseField(fieldname.SendingSource, "consent: an sms opt-out is for everything", i18n.ErrorsSendingSourceSms)

// ErrWhatsAppSource refuses a hand-recorded WhatsApp opt-out of a narrower source: it is
// Channel-wide.
var ErrWhatsAppSource = validation.RefuseField(fieldname.SendingSource, "consent: a whatsapp opt-out is for everything", i18n.ErrorsSendingSourceWhatsapp)

// stopPhone records the Channel-wide opt-out of a phone number in E.164 (scope `everything`, on sms
// or whatsapp): no message of the Workspace goes to it there, whichever sender, Broadcast or
// Automation (ADR 0077).
// Like an opt-out of everything on email it deletes the number's Confirmation on the Channel, so stale consent
// never reactivates: only a new Confirmation (the START that lifts the opt-out) makes the number
// reachable again; the Confirmation's Event stays as proof. It returns the id of the opt-out it
// wrote, 0 when the number had one already: that changes nothing, and keeps the way it first
// stopped. via is how the person stopped, which the Contact card shows, and at when: a stop older
// than the number's opt-out state is superseded and changes nothing (ADR 0154). Run it inside the
// transaction s is bound to.
func (m *Module) stopPhone(ctx context.Context, s *scoped.Scoped, channel channels.Channel, number string, via unsubscribevia.Via, at consentorder.Occurrence) (unsubscribes.Change, error) {
	change, err := m.unsubs.AddPhone(ctx, s, unsubscribes.AddPhoneInput{Channel: channel, Number: number, Via: via, At: at})
	if err != nil || change.ID == 0 {
		return change, err
	}
	if err := m.confirmations.Withdraw(ctx, s, confirmations.WithdrawInput{Channel: channel, Destination: number, At: at}); err != nil {
		return unsubscribes.Change{}, fmt.Errorf("drop confirmation: %w", err)
	}
	return change, nil
}

// phoneStop is a number's stop as the module applies it, whether the channel observed it (the
// sendingevents.SmsStopObserved its subscriber reacts to) or a person recorded it by hand
// (SMSUnsubscribe, WhatsAppUnsubscribe): the number, how the person stopped, the text whose link they followed and
// whom it was sent to, and when.
type phoneStop struct {
	Channel channels.Channel
	// Source is what was left: the zero value is everything, and only a WhatsApp link names less.
	Source                                                  sendingsource.Source
	Phone, Via, DedupID                                     string
	OutboundMessageID, ContactID, BroadcastID, AutomationID int64
	At                                                      time.Time
}

// recordPhoneStop applies a stop of a phone number in the order it occurred (ADR 0154): one older than
// the consent standing changes nothing and is recorded as contact.consent_superseded; a new one
// records the opt-out, the Contact's sms.unsubscribed or whatsapp.unsubscribed and, for a link of a text, the Broadcast's or
// Automation's count. Run it inside the transaction s is bound to.
func (m *Module) recordPhoneStop(ctx context.Context, s *scoped.Scoped, stop phoneStop) error {
	// A stop through the WhatsApp user id of an erased person names the number's hash alone (ADR
	// 0155): the opt-out is kept by it, and there is no Contact to tell.
	if phone.IsHash(stop.Phone) {
		via, err := viaOf(stop.Via)
		if err != nil {
			return err
		}
		_, err = m.stopPhone(ctx, s, stop.Channel, stop.Phone, via, consentorder.At(stop.At))
		return err
	}
	number, err := unsubscribes.PhoneNumber(stop.Phone)
	if err != nil {
		return err
	}
	via, err := viaOf(stop.Via)
	if err != nil {
		return err
	}
	source := cmp.Or(stop.Source, sendingsource.Everything())
	var change unsubscribes.Change
	if source == sendingsource.Everything() {
		change, err = m.stopPhone(ctx, s, stop.Channel, number, via, consentorder.At(stop.At))
	} else {
		// One source left: the Confirmation stands, since the number still receives the rest.
		change, err = m.unsubs.Add(ctx, s, unsubscribes.OptOut{
			Channel: stop.Channel, Destination: number, Source: source, ContactID: stop.ContactID, Via: via, At: consentorder.At(stop.At),
		})
	}
	if err != nil {
		return err
	}
	if change.Superseded {
		// A stop of everything names no scope; only a WhatsApp link leaves less.
		var scope string
		if source != sendingsource.Everything() {
			scope = source.String()
		}
		return m.superseded.Publish(ctx, s, consentstamps.Key{Channel: stop.Channel, Destination: number, Source: source}, contactevents.ConsentSuperseded{
			Observation: events.ObservationStop, ObservedAt: stop.At, Via: stop.Via, DedupID: stop.DedupID, Scope: scope,
		})
	}
	if change.ID == 0 {
		return nil
	}
	switch stop.Channel {
	case channels.SMS:
		if err := m.bus.PublishIn(ctx, s, &contactevents.SmsOptOutRecorded{WorkspaceID: s.WorkspaceID(), Phone: stop.Phone, ObservedAt: stop.At}); err != nil {
			return err
		}
	case channels.Email, channels.Telegram, channels.WhatsApp:
		// Only an SMS stop owes the internal fact.
	}
	// The public Event is the Contact's projection of the transition; the Broadcast's count
	// follows the internal fact below alone, so it counts the opt-out once.
	if err := m.publishPhoneUnsubscribed(ctx, s, stop, number, change.ID); err != nil {
		return err
	}
	if attributesPhoneStop(stop) {
		return m.bus.PublishIn(ctx, s, &contactevents.MessageUnsubscribed{WorkspaceID: s.WorkspaceID(), OutboundMessageID: stop.OutboundMessageID, ObservedAt: stop.At})
	}
	return nil
}

// publishPhoneUnsubscribed records the stop's Channel's unsubscribed Event for the Contact whose phone the number is (a
// number is one Contact's at most in a Workspace); a number no Contact has gets none. The Event is
// keyed by the opt-out it reports: a new stop after a START is a new Event. Only a person following
// the unsubscribe link of a text they received names its Broadcast or Automation (ADR 0115), and
// only on the Event of the Contact the text was sent to: a number that has moved to another Contact
// since records that Contact's opt-out, naming none. A STOP, a refused send or an opt-out by hand
// names none either.
func (m *Module) publishPhoneUnsubscribed(ctx context.Context, s *scoped.Scoped, stop phoneStop, number string, optOutID int64) error {
	c, err := contactlock.New().Reference(ctx, s, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the number's contact: %w", err)
	}
	e := contactevents.SmsUnsubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: number,
		Via: stop.Via, DedupID: fmt.Sprintf("opt-out:%d", optOutID),
	}
	if attributesPhoneStop(stop) && stop.ContactID == c.ID {
		e.BroadcastID, e.AutomationID = stop.BroadcastID, stop.AutomationID
	}
	switch stop.Channel {
	case channels.SMS:
		return m.bus.PublishIn(ctx, s, &e)
	case channels.WhatsApp:
		return m.bus.PublishIn(ctx, s, &contactevents.WhatsAppUnsubscribed{
			ObservedAt: stop.At, WorkspaceID: e.WorkspaceID, ContactID: e.ContactID, Email: e.Email, Phone: e.Phone, Via: e.Via,
			BroadcastID: e.BroadcastID, AutomationID: e.AutomationID, DedupID: e.DedupID,
			Scope: cmp.Or(stop.Source, sendingsource.Everything()).String(),
		})
	case channels.Email, channels.Telegram:
	}
	return fmt.Errorf("channelstop: no phone stop on channel %q", stop.Channel)
}

// attributesPhoneStop reports whether the stop is a person's action on a text they received: only
// that attributes the opt-out to the text's Broadcast or Automation (ADR 0115).
func attributesPhoneStop(stop phoneStop) bool {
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
// (EmailUnsubscribe, SMSUnsubscribe, TelegramUnsubscribe, WhatsAppUnsubscribe).
func (m *Module) Unsubscribe(ctx context.Context, s *scoped.Scoped, channel channels.Channel, in HandStop) (*ent.Unsubscribe, error) {
	switch channel {
	case channels.Email:
		return m.EmailUnsubscribe(ctx, s, in)
	case channels.SMS:
		return m.SMSUnsubscribe(ctx, s, in)
	case channels.Telegram:
		return m.TelegramUnsubscribe(ctx, s, in)
	case channels.WhatsApp:
		return m.WhatsAppUnsubscribe(ctx, s, in)
	}
	return nil, fmt.Errorf("channelstop: no opt-out on channel %q", channel)
}

// SMSUnsubscribe records an SMS opt-out that reached the Workspace by another route: the number
// gets no more texts, whichever sender. Such an opt-out is Channel-wide, so only the `everything`
// source is accepted. Idempotent. The stop is the module's own fact: it is applied here, as the
// Telegram twin's is, and publishes the Contact's events, not the channel's observation.
func (m *Module) SMSUnsubscribe(ctx context.Context, s *scoped.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	return m.phoneUnsubscribe(ctx, s, channels.SMS, in, ErrSMSSource)
}

// WhatsAppUnsubscribe records a WhatsApp opt-out that reached the Workspace by another route: the
// number gets no more WhatsApp messages from the Workspace. It is SMSUnsubscribe on whatsapp.
func (m *Module) WhatsAppUnsubscribe(ctx context.Context, s *scoped.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	return m.phoneUnsubscribe(ctx, s, channels.WhatsApp, in, ErrWhatsAppSource)
}

// LinkStop is the person following the unsubscribe link of a WhatsApp message, or choosing to stop
// on the Preference page it opens.
type LinkStop struct {
	Destination string
	// Source is what the person chose to leave; the zero value is everything.
	Source                                                  sendingsource.Source
	OutboundMessageID, ContactID, BroadcastID, AutomationID int64
	At                                                      time.Time
}

// StopWhatsAppByLink records the WhatsApp opt-out of a followed link, of the source the person
// chose (the one way a WhatsApp opt-out is narrower than everything), naming the
// message's Broadcast or Automation (ADR 0115). Run it inside the transaction s is bound to.
func (m *Module) StopWhatsAppByLink(ctx context.Context, s *scoped.Scoped, in LinkStop) error {
	return m.recordPhoneStop(ctx, s, phoneStop{
		Channel: channels.WhatsApp, Source: in.Source, Phone: in.Destination, Via: events.UnsubscribedByLink, At: in.At,
		OutboundMessageID: in.OutboundMessageID, ContactID: in.ContactID, BroadcastID: in.BroadcastID, AutomationID: in.AutomationID,
	})
}

func (m *Module) phoneUnsubscribe(ctx context.Context, s *scoped.Scoped, channel channels.Channel, in HandStop, narrower error) (*ent.Unsubscribe, error) {
	number, err := unsubscribes.Destination(channel, in.Destination)
	if err != nil {
		return nil, err
	}
	if !AcceptsHand(channel, in.Source, in.Via) {
		return nil, narrower
	}
	stop := phoneStop{Channel: channel, Phone: number, Via: in.Via, At: in.occurredAt(m.now)}
	if err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.recordPhoneStop(ctx, ts, stop)
	}); err != nil {
		return nil, err
	}
	return m.unsubs.PhoneOptOut(ctx, s, channel, number)
}
