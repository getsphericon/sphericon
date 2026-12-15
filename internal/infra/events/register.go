package events

import "github.com/getsphericon/sphericon/internal/vocabulary/systemevent"

// Register adds every event type to r: each bus name with the constructor of its concrete type, all
// variants ours and finite (no catch-all). internal/app's EventRegistry is the one caller that
// builds the registry the composition root and the test harness share (ADR 0263); a context's
// types move to a <context>events package with a Register of its own that the app function calls.
func Register(r *Registry) {
	r.Register(NameWorkspaceCreated, func() DomainEvent { return &WorkspaceCreated{} })
	r.Register(NameSmsOptOutRecorded, func() DomainEvent { return &SmsOptOutRecorded{} })
	r.Register(NameEmailSuppressionRecorded, func() DomainEvent { return &EmailSuppressionRecorded{} })
	r.Register(NameSmsSuppressionRecorded, func() DomainEvent { return &SmsSuppressionRecorded{} })
	r.Register(NameMessageUnsubscribed, func() DomainEvent { return &MessageUnsubscribed{} })
	r.Register(systemevent.ContactCreated, func() DomainEvent { return &ContactCreated{} })
	r.Register(systemevent.ContactErased, func() DomainEvent { return &ContactErased{} })
	r.Register(systemevent.MarketingConfirmed, func() DomainEvent { return &MarketingConfirmed{} })
	r.Register(systemevent.SmsConfirmed, func() DomainEvent { return &SmsConfirmed{} })
	r.Register(NameCollected, func() DomainEvent { return &CollectedEvent{} })
	r.Register(systemevent.ContactTagged, func() DomainEvent { return &ContactTagChange{} })
	r.Register(systemevent.ContactUntagged, func() DomainEvent { return &ContactTagChange{} })
	r.Register(systemevent.ContactFieldChanged, func() DomainEvent { return &ContactFieldChanged{} })
	r.Register(systemevent.TelegramBound, func() DomainEvent { return &BindingChange{} })
	r.Register(systemevent.TelegramUnbound, func() DomainEvent { return &BindingChange{} })
	r.Register(systemevent.TelegramReceived, func() DomainEvent { return &TelegramReceived{} })
	r.Register(systemevent.TelegramUnsubscribed, func() DomainEvent { return &TelegramUnsubscribed{} })
	r.Register(systemevent.TelegramResubscribed, func() DomainEvent { return &TelegramResubscribed{} })
	r.Register(systemevent.SmsUnsubscribed, func() DomainEvent { return &SmsUnsubscribed{} })
	r.Register(systemevent.EmailResubscribed, func() DomainEvent { return &EmailResubscribed{} })
	r.Register(systemevent.ContactConsentSuperseded, func() DomainEvent { return &ConsentSuperseded{} })
	r.Register(systemevent.EmailEngagementTrackingGranted, func() DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.EmailEngagementTrackingDenied, func() DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(systemevent.SmsEngagementTrackingGranted, func() DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.SmsEngagementTrackingDenied, func() DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(systemevent.TelegramEngagementTrackingGranted, func() DomainEvent { return &EngagementTrackingGranted{} })
	r.Register(systemevent.TelegramEngagementTrackingDenied, func() DomainEvent { return &EngagementTrackingDenied{} })
	r.Register(NameAttentionOpened, func() DomainEvent { return &AttentionChange{} })
	r.Register(NameAttentionResolved, func() DomainEvent { return &AttentionChange{} })
	r.Register(NameAuditEntry, func() DomainEvent { return &AuditEntry{} })

	r.Register(NameWorkspaceAbuseWarned, func() DomainEvent { return &AbuseWarned{} })
	r.Register(NameWebhookEndpointDisabled, func() DomainEvent { return &WebhookEndpointDisabled{} })
	r.Register(NameNotifyQueued, func() DomainEvent { return &NotifyQueued{} })
}
