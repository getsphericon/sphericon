package outboundmessages

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Observation is the anonymous report measurement carried to its owner after publication.
// Neither Contact identity nor the original event payload is needed to update a delivery row.
type Observation struct {
	MessageID  int64     `json:"messageId"`
	Action     string    `json:"action"`
	ObservedAt time.Time `json:"observedAt"`
	// BounceKind is the kind of a bounce (systemevent.BounceKindHard, Soft or Sender), "" for any
	// other observation.
	BounceKind string `json:"bounceKind,omitempty"`
}

// HardBounce reports whether the observation is a hard bounce (ADR 0269).
func (o Observation) HardBounce() bool {
	return o.Action == systemevent.EmailBounced && o.BounceKind == systemevent.BounceKindHard
}

// ObservationOf selects lasting report measurements (an unsubscribe by a message's link among them), excluding machine engagement and SMS's
// final-state transition. It reads only the typed event, never mutable rows.
func ObservationOf(env events.Envelope, ev events.DomainEvent) (Observation, bool) {
	o := Observation{ObservedAt: env.OccurredAt}
	switch e := ev.(type) {
	case *sendingevents.EmailEngagement:
		if e.Machine || (e.Action != systemevent.EmailOpened && e.Action != systemevent.EmailClicked) {
			return o, false
		}
		o.MessageID, o.Action = e.OutboundMessageID, e.Action
	case *sendingevents.EmailDelivery:
		if e.Action != systemevent.EmailDelivered && e.Action != systemevent.EmailBounced && e.Action != systemevent.EmailComplained {
			return o, false
		}
		o.MessageID, o.Action, o.BounceKind = e.OutboundMessageID, e.Action, e.BounceKind
	case *sendingevents.SmsClicked:
		if e.Machine {
			return o, false
		}
		o.MessageID, o.Action = e.OutboundMessageID, systemevent.SmsClicked
	case *sendingevents.TelegramClicked:
		if e.Machine {
			return o, false
		}
		o.MessageID, o.Action = e.OutboundMessageID, systemevent.TelegramClicked
	case *contactevents.MessageUnsubscribed:
		o.MessageID, o.Action = e.OutboundMessageID, contactevents.NameMessageUnsubscribed
		// The publisher's own moment of the opt-out (a Telegram stop carries the button press's);
		// the envelope holds the same one when it is set, the moment of recording when it is not.
		if !e.ObservedAt.IsZero() {
			o.ObservedAt = e.ObservedAt
		}
	default:
		return o, false
	}
	return o, o.MessageID != 0
}

// RecordObservation keeps the earliest observation regardless of delivery order or retries.
// An anonymous Outbound message is still a report record; this updates no personal field.
func (m *Module) RecordObservation(ctx context.Context, s *ent.Scoped, o Observation) error {
	switch o.Action {
	case systemevent.EmailOpened:
		_, err := m.StampOpened(ctx, s, o.MessageID, o.ObservedAt)
		return err
	case systemevent.EmailClicked, systemevent.SmsClicked, systemevent.TelegramClicked:
		_, err := m.StampClicked(ctx, s, o.MessageID, o.ObservedAt)
		return err
	case contactevents.NameMessageUnsubscribed:
		_, err := m.StampUnsubscribed(ctx, s, o.MessageID, o.ObservedAt)
		return err
	case systemevent.EmailDelivered:
		return stampDelivery(ctx, s, o.MessageID, ResultDelivered, o.ObservedAt)
	case systemevent.EmailBounced:
		if err := stampDelivery(ctx, s, o.MessageID, ResultBounced, o.ObservedAt); err != nil {
			return err
		}
		if o.HardBounce() {
			return stampHardBounce(ctx, s, o.MessageID, o.ObservedAt)
		}
		return nil
	case systemevent.EmailComplained:
		return stampDelivery(ctx, s, o.MessageID, ResultComplained, o.ObservedAt)
	default:
		return fmt.Errorf("unknown message observation %q", o.Action)
	}
}
