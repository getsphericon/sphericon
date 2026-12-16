// Package sendingevents holds the domain events of the sending context: what a Channel's provider
// reported of a message (delivery, engagement, clicks, a text received), the observations of a
// stop or a start that the contacts consume, and the changes of the Sending domains and Tracking
// hosts. Its types, their webhook shapes and samples and their erasure policy live here (ADR
// 0263), so a change to one rebuilds the packages that read sending's events and not the bus.
package sendingevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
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

	r.Register(systemevent.EmailSent, func() events.DomainEvent { return &EmailEngagement{} })
	r.Register(systemevent.EmailOpened, func() events.DomainEvent { return &EmailEngagement{} })
	r.Register(systemevent.EmailClicked, func() events.DomainEvent { return &EmailEngagement{} })
	r.Register(systemevent.EmailDelivered, func() events.DomainEvent { return &EmailDelivery{} })
	r.Register(systemevent.EmailDelayed, func() events.DomainEvent { return &EmailDelivery{} })
	r.Register(systemevent.EmailDropped, func() events.DomainEvent { return &EmailDelivery{} })
	r.Register(systemevent.EmailBounced, func() events.DomainEvent { return &EmailDelivery{} })
	r.Register(systemevent.EmailComplained, func() events.DomainEvent { return &EmailDelivery{} })

	r.Register(systemevent.TelegramSent, func() events.DomainEvent { return &TelegramSent{} })
	r.Register(systemevent.TelegramClicked, func() events.DomainEvent { return &TelegramClicked{} })
	r.Register(systemevent.SmsReceived, func() events.DomainEvent { return &SmsReceived{} })
	r.Register(systemevent.SmsSent, func() events.DomainEvent { return &SmsSent{} })
	r.Register(systemevent.SmsDelivered, func() events.DomainEvent { return &SmsDelivery{} })
	r.Register(systemevent.SmsUndelivered, func() events.DomainEvent { return &SmsDelivery{} })
	r.Register(systemevent.SmsClicked, func() events.DomainEvent { return &SmsClicked{} })
}
