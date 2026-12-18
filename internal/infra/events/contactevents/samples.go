package contactevents

import (
	"cmp"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The sample event of each type a Webhook endpoint receives (events.WebhookSampled): every field
// set, the way a real event sets it.

func (e *ContactCreated) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactCreated{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail}
	return e
}

func (e *ContactErased) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactErased{
		WorkspaceID: s.WorkspaceID, SubjectID: "customer-1", IdentifierKind: IdentifiedByEmail, RequesterKind: events.ActorAPIToken, RequesterID: 1,
		ContactID: events.SampleContactID, Visitors: []visitornamespace.Visitor{{VisitorID: "visitor-1", Namespace: visitornamespace.Tracker}},
		EmailHash: "5d41402abc4b2a76b9719d911017c592", PhoneHash: "7d793037a0760186574b0282f2f435e7",
	}
	return e
}

func (e *MarketingConfirmed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = MarketingConfirmed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Provenance: "imported", IP: "192.0.2.1",
		Wording: "Send me offers", Source: "checkout", Brand: "Example",
	}
	return e
}

func (e *SmsConfirmed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsConfirmed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Phone: events.SamplePhone, Provenance: "imported",
		Wording: "Text me offers", Source: "checkout", Brand: "Example",
	}
	return e
}

func (e *ContactTagChange) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactTagChange{Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Tag: "vip"}
	return e
}

func (e *ContactFieldChanged) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactFieldChanged{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Key: "plan", Value: "pro"}
	return e
}

func (e *BindingChange) WebhookSample(s events.Sample) events.DomainEvent {
	*e = BindingChange{Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: sampleIntegration}
	return e
}

func (e *TelegramReceived) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramReceived{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: sampleIntegration, Text: "Hello"}
	return e
}

func (e *TelegramUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramUnsubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Destination: "123456789", IntegrationID: sampleIntegration,
		Via: events.UnsubscribedByButton, BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation, Scope: sendingsource.Everything().String(),
	}
	return e
}

func (e *SmsUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsUnsubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone, Via: events.UnsubscribedByKeyword,
		BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation,
	}
	return e
}

func (e *EmailUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailUnsubscribed{
		ObservedAt: s.At, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		BroadcastID: sampleBroadcastID, SendingSource: sendingsource.KindTopic, AutomationID: sampleAutomation, TopicID: sampleTopic,
		OutboundMessageID: sampleMessageID, Via: events.UnsubscribedByLink,
	}
	return e
}

func (e *EmailResubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailResubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Source: sendingsource.KindEverything,
		Via: events.ResubscribedViaConfirmation, ObservedAt: s.At,
	}
	return e
}

func (e *TelegramResubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramResubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		Destination: "123456789", IntegrationID: sampleIntegration, Source: sendingsource.KindAutomation,
		AutomationID: sampleAutomation, Via: events.ResubscribedViaPage, ObservedAt: s.At,
	}
	return e
}

func (e *ConsentSuperseded) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ConsentSuperseded{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID,
		Observation: events.ObservationStop, Via: events.UnsubscribedByLink, Provenance: "page", IntegrationID: sampleIntegration, ObservedAt: s.At,
	}
	channel, destination := sampleDestination(s.Channel)
	return e.On(channel, destination)
}

// WebhookSample is the sample of contact.opt_outs_carried: a Broadcasts and an Automation opt-out
// carried to a new address.
func (e *OptOutsCarried) WebhookSample(s events.Sample) events.DomainEvent {
	*e = OptOutsCarried{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID,
		Sources: []CarriedSource{{Kind: sendingsource.KindBroadcasts}, {Kind: sendingsource.KindAutomation, AutomationID: sampleAutomation}, {Kind: sendingsource.KindTopic, TopicID: sampleTopic}},
		Via:     CarriedByAddressChange, ObservedAt: s.At,
	}
	channel, destination := sampleDestination(s.Channel)
	return e.On(channel, destination)
}

func sampleDestination(selected string) (channels.Channel, string) {
	channel := cmp.Or(channels.Channel(selected), channels.Email)
	if channel == channels.SMS {
		return channel, events.SamplePhone
	}
	return channel, events.SampleEmail
}

func (e *EngagementTrackingGranted) WebhookSample(s events.Sample) events.DomainEvent {
	e.EngagementTracking = sampleTracking(s, systemevent.EngagementTrackingGrantedActions)
	return e
}

func (e *EngagementTrackingDenied) WebhookSample(s events.Sample) events.DomainEvent {
	e.EngagementTracking = sampleTracking(s, systemevent.EngagementTrackingDeniedActions)
	return e
}

// sampleTracking is the consent of the Channel whose action in actions is the sample's name.
func sampleTracking(s events.Sample, actions map[channels.Channel]string) EngagementTracking {
	destinations := map[channels.Channel]string{channels.Email: events.SampleEmail, channels.SMS: events.SamplePhone, channels.Telegram: "123456789"}
	for channel, action := range actions {
		if action == s.Name {
			return EngagementTracking{
				WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Channel: channel, Destination: destinations[channel],
				Provenance: "page", OccurredAt: s.At,
			}
		}
	}
	return EngagementTracking{WorkspaceID: s.WorkspaceID}
}
