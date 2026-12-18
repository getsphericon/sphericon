// Package sendingevents holds the domain events of the sending context: what a Channel's provider
// reported of a message (delivery, engagement, clicks, a text received), the observations of a
// stop or a start that the contacts consume, and the changes of the Sending domains and Tracking
// hosts. Its types, their webhook shapes and samples and their erasure policy live here (ADR
// 0263), so a change to one rebuilds the packages that read sending's events and not the bus.
package sendingevents

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Register adds the sending context's event types to r.
func Register(r *events.Registry) {
	r.Register(NameSendingDomainVerified, func() events.DomainEvent { return &SendingDomainVerified{} })
	r.Register(NameSendingDomainVerificationLost, func() events.DomainEvent { return &SendingDomainVerificationLost{} })
	r.Register(NameTrackingDomainChanged, func() events.DomainEvent { return &TrackingDomainChanged{} })
	r.Register(NameTrackingDomainReplaced, func() events.DomainEvent { return &TrackingDomainReplaced{} })
	r.Register(NameTrackingDomainRemoved, func() events.DomainEvent { return &TrackingDomainRemoved{} })

	r.Register(NameTelegramResumeObserved, func() events.DomainEvent { return &TelegramResumeObserved{} })
	r.Register(NameTelegramStopObserved, func() events.DomainEvent { return &TelegramStopObserved{} })
	r.Register(NameSmsStopObserved, func() events.DomainEvent { return &SmsStopObserved{} })
	r.Register(NameSmsStartObserved, func() events.DomainEvent { return &SmsStartObserved{} })
	r.Register(NameSmsBroadcastContentChanged, func() events.DomainEvent { return &SmsBroadcastContentChanged{} })
	r.Register(NameSmsDestinationUnreachable, func() events.DomainEvent { return &SmsDestinationUnreachable{} })

	for _, action := range systemevent.MessageOutcomeActions {
		r.Register(action, func() events.DomainEvent { return &MessageOutcome{} })
	}
	for _, ch := range []channels.Channel{channels.Email, channels.SMS, channels.Telegram} {
		r.DecodeAlias(string(ch)+".sent", systemevent.MessageSent, func(ev events.DomainEvent) error {
			outcome, ok := ev.(*MessageOutcome)
			if !ok {
				return fmt.Errorf("expected MessageOutcome, got %T", ev)
			}
			outcome.Action, outcome.Channel = systemevent.MessageSent, ch
			switch ch {
			case channels.Email:
				outcome.Destination = outcome.Email
			case channels.SMS, channels.Telegram:
			}
			return nil
		})
	}
	r.Register(systemevent.EmailOpened, func() events.DomainEvent { return &EmailEngagement{} })
	r.Register(systemevent.MessageClicked, func() events.DomainEvent { return &MessageClick{} })
	for _, ch := range []channels.Channel{channels.Email, channels.SMS, channels.Telegram} {
		r.DecodeAlias(string(ch)+".clicked", systemevent.MessageClicked, func(ev events.DomainEvent) error {
			click, ok := ev.(*MessageClick)
			if !ok {
				return fmt.Errorf("expected MessageClick, got %T", ev)
			}
			click.Channel = ch
			switch ch {
			case channels.Email:
				click.Destination = click.Email
			case channels.SMS, channels.Telegram:
			}
			return nil
		})
	}
	r.Register(systemevent.EmailDelayed, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailDropped, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailBounced, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailComplained, func() events.DomainEvent { return &MessageDelivery{} })

	r.Register(systemevent.SmsReceived, func() events.DomainEvent { return &SmsReceived{} })
	r.Register(systemevent.MessageDelivered, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.MessageUndelivered, func() events.DomainEvent { return &MessageDelivery{} })
	for _, legacy := range []struct {
		name, action string
		channel      channels.Channel
	}{
		{"email.delivered", systemevent.MessageDelivered, channels.Email},
		{"sms.delivered", systemevent.MessageDelivered, channels.SMS},
		{"sms.undelivered", systemevent.MessageUndelivered, channels.SMS},
	} {
		r.DecodeAlias(legacy.name, legacy.action, func(ev events.DomainEvent) error {
			delivery, ok := ev.(*MessageDelivery)
			if !ok {
				return fmt.Errorf("expected MessageDelivery, got %T", ev)
			}
			delivery.Action, delivery.Channel = legacy.action, legacy.channel
			if legacy.action == systemevent.MessageUndelivered {
				delivery.Reason = "unknown"
			}
			return nil
		})
	}
}
