// Package contactevents holds the domain events of the contacts context: a Contact's life, its
// Tags and Custom fields, its Bindings, the consent it gave and took back, the opt-outs and
// suppressions recorded for its destinations, and the Telegram messages it sent. Its types, their
// webhook shapes and samples and their erasure policy live here (ADR 0263), so a change to one
// rebuilds the packages that read the contacts' events and not the bus.
package contactevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Register adds the contacts context's event types to r.
func Register(r *events.Registry) {
	r.Register(NameSmsOptOutRecorded, func() events.DomainEvent { return &SmsOptOutRecorded{} })
	r.Register(NameSuppressionAdded, func() events.DomainEvent { return &SuppressionChange{} })
	r.Register(NameSuppressionLifted, func() events.DomainEvent { return &SuppressionChange{} })
	r.Register(NameEmailSuppressionRecorded, func() events.DomainEvent { return &EmailSuppressionRecorded{} })
	r.Register(NameSmsSuppressionRecorded, func() events.DomainEvent { return &SmsSuppressionRecorded{} })
	r.Register(NameMessageUnsubscribed, func() events.DomainEvent { return &MessageUnsubscribed{} })
	r.Register(systemevent.VisitStarted, func() events.DomainEvent { return &VisitStarted{} })
	r.Register(systemevent.ContactMerged, func() events.DomainEvent { return &ContactMerged{} })
	r.Register(systemevent.ContactCreated, func() events.DomainEvent { return &ContactCreated{} })
	r.Register(systemevent.ContactErased, func() events.DomainEvent { return &ContactErased{} })
	r.Register(systemevent.EmailConfirmed, func() events.DomainEvent { return &EmailConfirmed{} })
	r.Register(systemevent.EmailVerified, func() events.DomainEvent { return &EmailVerified{} })
	r.Register(systemevent.SmsConfirmed, func() events.DomainEvent { return &SmsConfirmed{} })
	r.Register(systemevent.ContactTagged, func() events.DomainEvent { return &ContactTagChange{} })
	r.Register(systemevent.ContactUntagged, func() events.DomainEvent { return &ContactTagChange{} })
	r.Register(systemevent.ContactFieldChanged, func() events.DomainEvent { return &ContactFieldChanged{} })
	r.Register(systemevent.TelegramBound, func() events.DomainEvent { return &BindingChange{} })
	r.Register(systemevent.TelegramUnbound, func() events.DomainEvent { return &TelegramUnbound{} })
	r.Register(systemevent.TelegramReceived, func() events.DomainEvent { return &TelegramReceived{} })
	r.Register(systemevent.TelegramUnsubscribed, func() events.DomainEvent { return &TelegramUnsubscribed{} })
	r.Register(systemevent.TelegramResubscribed, func() events.DomainEvent { return &TelegramResubscribed{} })
	r.Register(systemevent.SmsUnsubscribed, func() events.DomainEvent { return &SmsUnsubscribed{} })
	r.Register(systemevent.WhatsappConfirmed, func() events.DomainEvent { return &WhatsAppConfirmed{} })
	r.Register(systemevent.WhatsappUnsubscribed, func() events.DomainEvent { return &WhatsAppUnsubscribed{} })
	r.Register(systemevent.WhatsappResubscribed, func() events.DomainEvent { return &WhatsAppResubscribed{} })
	r.Register(systemevent.WhatsappNumberChanged, func() events.DomainEvent { return &WhatsAppNumberChanged{} })
	r.Register(systemevent.EmailUnsubscribed, func() events.DomainEvent { return &EmailUnsubscribed{} })
	r.Register(systemevent.EmailResubscribed, func() events.DomainEvent { return &EmailResubscribed{} })
	r.Register(systemevent.WhatsappEngagementTrackingGranted, func() events.DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.WhatsappEngagementTrackingDenied, func() events.DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(systemevent.ContactConsentSuperseded, func() events.DomainEvent { return &ConsentSuperseded{} })
	r.Register(systemevent.ContactOptOutsCarried, func() events.DomainEvent { return &OptOutsCarried{} })
	r.Register(systemevent.EmailEngagementTrackingGranted, func() events.DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.EmailEngagementTrackingDenied, func() events.DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(systemevent.SmsEngagementTrackingGranted, func() events.DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.SmsEngagementTrackingDenied, func() events.DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(systemevent.TelegramEngagementTrackingGranted, func() events.DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.TelegramEngagementTrackingDenied, func() events.DomainEvent { return &EngagementTrackingDenied{} })
}
