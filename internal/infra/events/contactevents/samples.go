package contactevents

import (
	"cmp"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The sample event of each type a Webhook endpoint receives (events.WebhookSampled): every field
// set, the way a real event sets it.

func (e *ContactCreated) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactCreated{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, CreatedVia: "api"}
	return e
}

func (e *ContactErased) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactErased{
		WorkspaceID: s.WorkspaceID, SubjectID: "customer-1", IdentifierKind: IdentifiedByEmail, RequesterKind: RequestedByAPIToken, RequesterID: 1,
		ContactID: events.SampleContactID, Visitors: []visitornamespace.Visitor{{VisitorID: "visitor-1", Namespace: visitornamespace.Tracker}},
		EmailHash: "5d41402abc4b2a76b9719d911017c592", PhoneHash: "7d793037a0760186574b0282f2f435e7",
	}
	return e
}

func (e *EmailConfirmed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailConfirmed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Provenance: provenance.DoubleOptIn, IP: "192.0.2.1",
		ObservedAt: s.At,
	}
	return e
}

func (e *EmailVerified) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailVerified{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Via: emailverifiedvia.Server}
	return e
}

func (e *SmsConfirmed) WebhookSample(s events.Sample) events.DomainEvent {
	lifted := true
	*e = SmsConfirmed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Phone: events.SamplePhone, Provenance: provenance.Keyword,
		ObservedAt: s.At, LiftedRefusal: &lifted,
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
	*e = BindingChange{Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: events.SampleIntegrationID}
	return e
}

func (e *TelegramUnbound) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramUnbound{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: events.SampleIntegrationID, Via: systemevent.TelegramUnboundGone}
	return e
}

func (e *TelegramReceived) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramReceived{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: events.SampleIntegrationID, Text: "Hello"}
	return e
}

func (e *TelegramUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramUnsubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Destination: events.SampleDestination(channels.Telegram), IntegrationID: events.SampleIntegrationID,
		Via: events.UnsubscribedByButton, BroadcastID: events.SampleBroadcastID, AutomationID: events.SampleAutomationID, Scope: sendingsource.Everything().String(),
	}
	return e
}

func (e *SmsUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsUnsubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone, Via: events.UnsubscribedByKeyword,
		BroadcastID: events.SampleBroadcastID, AutomationID: events.SampleAutomationID,
	}
	return e
}

func (e *EmailUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailUnsubscribed{
		ObservedAt: s.At, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		BroadcastID: events.SampleBroadcastID, SendingSource: sendingsource.KindTopic, AutomationID: events.SampleAutomationID, TopicID: sampleTopic,
		OutboundMessageID: events.SampleMessageID, Via: events.UnsubscribedByLink,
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
		Destination: events.SampleDestination(channels.Telegram), IntegrationID: events.SampleIntegrationID, Source: sendingsource.KindAutomation,
		AutomationID: events.SampleAutomationID, Via: events.ResubscribedViaPage, ObservedAt: s.At,
	}
	return e
}

func (e *ConsentSuperseded) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ConsentSuperseded{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID,
		Observation: events.ObservationStop, Via: events.UnsubscribedByLink, Provenance: "page", IntegrationID: events.SampleIntegrationID, ObservedAt: s.At,
	}
	channel, destination := sampleDestination(s.Channel)
	return e.On(channel, destination)
}

// WebhookSample is the sample of contact.opt_outs_carried: a Broadcasts and an Automation opt-out
// carried to a new address.
func (e *OptOutsCarried) WebhookSample(s events.Sample) events.DomainEvent {
	*e = OptOutsCarried{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID,
		Sources: []CarriedSource{{Kind: sendingsource.KindBroadcasts}, {Kind: sendingsource.KindAutomation, AutomationID: events.SampleAutomationID}, {Kind: sendingsource.KindTopic, TopicID: sampleTopic}},
		Via:     CarriedByAddressChange, ObservedAt: s.At,
	}
	channel, destination := sampleDestination(s.Channel)
	return e.On(channel, destination)
}

func sampleDestination(selected channels.Channel) (channel channels.Channel, destination string) {
	channel = cmp.Or(selected, channels.Email)
	return channel, events.SampleDestination(channel)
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
	channel, ok := lo.FindKey(actions, s.Name)
	if !ok {
		return EngagementTracking{WorkspaceID: s.WorkspaceID}
	}
	return EngagementTracking{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Channel: channel, Destination: events.SampleDestination(channel),
		Provenance: provenance.Page, OccurredAt: s.At,
	}
}
