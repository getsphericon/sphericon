// Package sendingevents holds the domain events of the sending context: what a Channel's provider
// reported of a message (delivery, engagement, clicks, a text received), the observations of a
// stop or a start that the contacts consume, and the changes of the Sending domains, Tracking
// hosts and Connections. Its types, their webhook shapes and samples and their erasure policy live here (ADR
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

	r.Register(NameConnectionSendingStopped, func() events.DomainEvent { return &ConnectionSendingStopped{} })
	r.Register(NameConnectionProbationStarted, func() events.DomainEvent { return &ConnectionProbationStarted{} })
	r.Register(NameConnectionSendingResumed, func() events.DomainEvent { return &ConnectionSendingResumed{} })

	r.Register(NameConnectionProviderSilent, func() events.DomainEvent { return &ConnectionProviderSilent{} })
	r.Register(NameConnectionProviderAnswered, func() events.DomainEvent { return &ConnectionProviderAnswered{} })

	r.Register(NameTelegramResumeObserved, func() events.DomainEvent { return &TelegramResumeObserved{} })
	r.Register(NameTelegramStopObserved, func() events.DomainEvent { return &TelegramStopObserved{} })
	r.Register(NameSmsStopObserved, func() events.DomainEvent { return &SmsStopObserved{} })
	r.Register(NameSmsStartObserved, func() events.DomainEvent { return &SmsStartObserved{} })
	r.Register(NameSmsBroadcastContentChanged, func() events.DomainEvent { return &SmsBroadcastContentChanged{} })
	r.Register(NameSmsDestinationUnreachable, func() events.DomainEvent { return &SmsDestinationUnreachable{} })
	r.Register(NameWhatsAppStartObserved, func() events.DomainEvent { return &WhatsAppStartObserved{} })
	r.Register(NameWhatsAppResumeObserved, func() events.DomainEvent { return &WhatsAppResumeObserved{} })
	r.Register(NameWhatsAppStopObserved, func() events.DomainEvent { return &WhatsAppStopObserved{} })
	r.Register(NameWhatsAppTemplateRefused, func() events.DomainEvent { return &WhatsAppTemplateRefused{} })

	for _, action := range systemevent.MessageOutcomeActions {
		r.Register(action, func() events.DomainEvent { return &MessageOutcome{} })
	}
	r.Register(systemevent.EmailOpened, func() events.DomainEvent { return &EmailEngagement{} })
	r.Register(systemevent.MessageClicked, func() events.DomainEvent { return &MessageClick{} })
	r.Register(systemevent.EmailDelayed, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailDropped, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailBounced, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.EmailComplained, func() events.DomainEvent { return &MessageDelivery{} })

	r.Register(systemevent.SmsReceived, func() events.DomainEvent { return &SmsReceived{} })
	r.Register(systemevent.WhatsappReceived, func() events.DomainEvent { return &WhatsAppReceived{} })
	r.Register(systemevent.WhatsappRead, func() events.DomainEvent { return &WhatsAppRead{} })
	r.Register(systemevent.MessageDelivered, func() events.DomainEvent { return &MessageDelivery{} })
	r.Register(systemevent.MessageUndelivered, func() events.DomainEvent { return &MessageDelivery{} })
}
