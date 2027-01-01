package channelstop

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Subscribers applies the consent reaction in the publication's transaction. The bus owns
// deduplication; this module owns the atomic stop and the distinction between observation and
// change. The bus that registers them is the module's own: the reaction publishes in the
// publication's transaction through it.
func (m *Module) Subscribers() []events.Subscriber {
	return []events.Subscriber{{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			switch ev.(type) {
			case *sendingevents.SmsStopObserved, *sendingevents.SmsStartObserved, *sendingevents.TelegramStopObserved, *sendingevents.TelegramResumeObserved, *sendingevents.WhatsAppStopObserved, *sendingevents.WhatsAppStartObserved, *sendingevents.WhatsAppResumeObserved:
				return true
			default:
				return false
			}
		},
		Handle: m.react,
	}}
}

// react applies an observation in the order it occurred (ADR 0154): the envelope's time is when it
// did (its ObservedAt, else when it was published). One older than the consent standing changes
// nothing and is recorded as contact.consent_superseded for the Contacts the Destination is theirs.
func (m *Module) react(ctx context.Context, s *scoped.Scoped, env events.Envelope, ev events.DomainEvent) error {
	switch e := ev.(type) {
	case *sendingevents.TelegramResumeObserved:
		at := consentorder.Occurrence{At: env.OccurredAt, IntegrationID: e.IntegrationID, Sequence: e.Sequence}
		lift, err := m.unsubs.LiftTelegram(ctx, s, e.Destination, at)
		switch {
		case err != nil:
			return err
		case !lift.Admitted:
			return m.superseded.Publish(ctx, s, consentstamps.Everything(channels.Telegram, e.Destination), contactevents.ConsentSuperseded{
				Observation: events.ObservationStart, IntegrationID: e.IntegrationID, DedupID: e.DedupID, ObservedAt: env.OccurredAt,
			})
		case lift.Lifted:
			return m.publishTelegramReturn(ctx, s, e, env.OccurredAt)
		}
		return nil
	case *sendingevents.TelegramStopObserved:
		// Only the press of a Topic message's button leaves a narrower source; every other stop is of
		// everything, the zero Source (ADR 0077).
		var source sendingsource.Source
		if e.TopicID != 0 {
			source = sendingsource.Topic(e.TopicID)
		}
		return m.StopTelegram(ctx, s, TelegramStop{
			Destination: e.Destination, IntegrationID: e.IntegrationID, Sequence: e.Sequence, Via: e.Via,
			OutboundMessageID: e.OutboundMessageID, ContactID: e.ContactID, BroadcastID: e.BroadcastID, AutomationID: e.AutomationID,
			At: env.OccurredAt, DedupKey: e.DedupID, Source: source,
		})
	case *sendingevents.SmsStartObserved:
		return m.start(ctx, s, channels.SMS, e.Phone, e.DedupID, env.OccurredAt)
	case *sendingevents.WhatsAppStartObserved:
		return m.start(ctx, s, channels.WhatsApp, e.Phone, e.DedupID, env.OccurredAt)
	case *sendingevents.WhatsAppResumeObserved:
		return m.resumeWhatsApp(ctx, s, e, env.OccurredAt)
	case *sendingevents.WhatsAppStopObserved:
		return m.stopWhatsApp(ctx, s, e, env.OccurredAt)
	case *sendingevents.SmsStopObserved:
		return m.recordPhoneStop(ctx, s, phoneStop{
			Channel: channels.SMS,
			Phone:   e.Phone, Via: e.Via, OutboundMessageID: e.OutboundMessageID, ContactID: e.ContactID,
			BroadcastID: e.BroadcastID, AutomationID: e.AutomationID, DedupID: e.DedupID, At: env.OccurredAt,
		})
	}
	return nil
}

// start reads a START a number texted on a phone Channel. One older than the Channel stop is
// superseded for the Channel, even if it lifted an earlier WhatsApp source refusal.
func (m *Module) start(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination, dedupID string, at time.Time) error {
	// An erased person's return lifts the opt-out kept by the hash and records no consent.
	if phone.IsHash(destination) {
		_, err := m.unsubs.LiftStart(ctx, s, unsubscribes.LiftPhoneInput{Channel: channel, Number: destination, At: consentorder.At(at)})
		return err
	}
	applied, err := m.confirmations.StartPhoneIn(ctx, s, confirmations.StartPhoneInInput{
		Channel: channel, Number: destination, DedupID: dedupID, At: consentorder.At(at),
	})
	if err != nil || applied {
		return err
	}
	return m.superseded.Publish(ctx, s, consentstamps.Everything(channel, destination), contactevents.ConsentSuperseded{
		Observation: events.ObservationStart, DedupID: dedupID, ObservedAt: at,
	})
}
