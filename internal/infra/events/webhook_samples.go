package events

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// SampleWebhook is the delivery of a sample event of the type eventType in the Workspace, a test
// delivery a member sends to an endpoint: its payload has the shape a real event of that type has
// (the contract's <Type>WebhookEvent), with placeholder values, under the delivery id given. A type
// no System event, Audit entry or Needs attention change has is a customer's own action.
func SampleWebhook(workspaceID int64, id, eventType string, at time.Time) (WebhookDelivery, error) {
	ev := sampleEvent(workspaceID, eventType, at)
	data, err := json.Marshal(ev)
	if err != nil {
		return WebhookDelivery{}, fmt.Errorf("events: marshal sample %q: %w", eventType, err)
	}
	return WebhookDeliveryOf(Envelope{
		ID: id, Name: ev.EventName(), Version: ev.EventVersion(), WorkspaceID: workspaceID,
		OccurredAt: at, RecordedAt: at, Data: data,
	})
}

// The placeholder values of a sample event.
const (
	sampleContactID   = 1001
	sampleEmail       = "person@example.com"
	samplePhone       = "+15555550100"
	sampleBroadcastID = 2001
	sampleAutomation  = 3001
	sampleIntegration = 4001
	sampleMessageID   = 5001
	sampleURL         = "https://example.com/offer"
)

// sampleEvent is an event of the type name with every field set, the way the type sets it.
//
//nolint:gocyclo // one case per event type a Webhook endpoint receives, flat on purpose
func sampleEvent(ws int64, name string, at time.Time) DomainEvent {
	newEvent, known := registry[name]
	if !known {
		return &CollectedEvent{
			WorkspaceID: ws, ContactID: sampleContactID, VisitorID: "visitor-1", SubjectID: "customer-1",
			Action: name, Email: sampleEmail, Phone: samplePhone, Properties: map[string]any{"plan": "pro"},
			OccurredAt: at,
		}
	}
	step := &automationstep.Sent{Version: 1}
	step.VersionID, step.StepID = 1, automationstep.NewID()
	switch ev := newEvent().(type) {
	case *ContactCreated:
		*ev = ContactCreated{WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail}
		return ev
	case *ContactErased:
		*ev = ContactErased{
			WorkspaceID: ws, SubjectID: "customer-1", IdentifierKind: "email", RequesterKind: ActorAPIToken, RequesterID: 1,
			ContactID: sampleContactID, Visitors: []visitornamespace.Visitor{{VisitorID: "visitor-1", Namespace: visitornamespace.Tracker}},
			EmailHash: "5d41402abc4b2a76b9719d911017c592", PhoneHash: "7d793037a0760186574b0282f2f435e7",
		}
		return ev
	case *EmailEngagement:
		*ev = EmailEngagement{
			ObservedAt: at, Action: name, WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail,
			BroadcastID: sampleBroadcastID, URL: sampleURL, Machine: false, Surface: "broadcast",
			SendingSource: sendingsource.KindBroadcasts, SendingDomain: "mail.example.com", AutomationID: sampleAutomation,
			OutboundMessageID: sampleMessageID, ProviderMessageID: "provider-message-1", AutomationStep: step, Via: UnsubscribedByLink,
		}
		return ev
	case *EmailDelivery:
		*ev = EmailDelivery{
			ObservedAt: at, Action: name, WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail,
			StatusCode: "5.1.1", BounceKind: "hard", Provider: "ses", SendingDomain: "mail.example.com",
			Reason: "mailbox does not exist", ProviderMessageID: "provider-message-1", OutboundMessageID: sampleMessageID,
			Surface: "broadcast", SendingSource: sendingsource.KindBroadcasts, BroadcastID: sampleBroadcastID,
			AutomationID: sampleAutomation,
		}
		return ev
	case *MarketingConfirmed:
		*ev = MarketingConfirmed{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Provenance: "imported", IP: "192.0.2.1",
			Wording: "Send me offers", Source: "checkout", Brand: "Example",
		}
		return ev
	case *SmsConfirmed:
		*ev = SmsConfirmed{
			WorkspaceID: ws, ContactID: sampleContactID, Phone: samplePhone, Provenance: "imported",
			Wording: "Text me offers", Source: "checkout", Brand: "Example",
		}
		return ev
	case *ContactTagChange:
		*ev = ContactTagChange{Action: name, WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Tag: "vip"}
		return ev
	case *ContactFieldChanged:
		*ev = ContactFieldChanged{WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Key: "plan", Value: "pro"}
		return ev
	case *EnrollmentChange:
		*ev = EnrollmentChange{Action: name, WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, AutomationID: sampleAutomation}
		return ev
	case *BindingChange:
		*ev = BindingChange{Action: name, WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, IntegrationID: sampleIntegration}
		return ev
	case *TelegramReceived:
		*ev = TelegramReceived{WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, IntegrationID: sampleIntegration, Text: "Hello"}
		return ev
	case *SmsReceived:
		*ev = SmsReceived{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Phone: samplePhone,
			IntegrationID: sampleIntegration, Text: "Hello",
		}
		return ev
	case *TelegramSent:
		*ev = TelegramSent(sampleSent(ws, "123456789"))
		return ev
	case *SmsSent:
		*ev = SmsSent(sampleSent(ws, samplePhone))
		return ev
	case *SmsDelivery:
		sent := sampleSent(ws, samplePhone)
		*ev = SmsDelivery{
			Action: name, WorkspaceID: ws, ContactID: sent.ContactID, Email: sent.Email, IntegrationID: sent.IntegrationID,
			Destination: sent.Destination, ErrorCode: "30003", BroadcastID: sent.BroadcastID, AutomationID: sent.AutomationID,
			OutboundMessageID: sent.OutboundMessageID, Surface: sent.Surface, SendingSource: sent.SendingSource,
		}
		return ev
	case *SmsClicked:
		*ev = SmsClicked(sampleClick(ws, samplePhone, at, step))
		return ev
	case *TelegramClicked:
		*ev = TelegramClicked(sampleClick(ws, "123456789", at, step))
		return ev
	case *TelegramUnsubscribed:
		*ev = TelegramUnsubscribed{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Destination: "123456789", IntegrationID: sampleIntegration,
			Via: UnsubscribedByButton, BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation,
		}
		return ev
	case *SmsUnsubscribed:
		*ev = SmsUnsubscribed{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Phone: samplePhone, Via: UnsubscribedByKeyword,
			BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation,
		}
		return ev
	case *EmailResubscribed:
		*ev = EmailResubscribed{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Source: sendingsource.KindEverything,
			Via: ResubscribedViaConfirmation, ObservedAt: at,
		}
		return ev
	case *TelegramResubscribed:
		*ev = TelegramResubscribed{WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Destination: "123456789", IntegrationID: sampleIntegration, ObservedAt: at}
		return ev
	case *ConsentSuperseded:
		*ev = ConsentSuperseded{
			WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, Phone: samplePhone, Channel: string(channels.Email),
			Observation: ObservationStop, Via: UnsubscribedByLink, Provenance: "page", IntegrationID: sampleIntegration, ObservedAt: at,
		}
		return ev
	case *OptOutsCarried:
		*ev = sampleOptOutsCarried(ws, at)
		return ev
	case *EngagementTrackingGranted:
		ev.EngagementTracking = sampleTracking(ws, name, grantedActions, at)
		return ev
	case *EngagementTrackingDenied:
		ev.EngagementTracking = sampleTracking(ws, name, deniedActions, at)
		return ev
	case *AttentionChange:
		*ev = AttentionChange{
			WorkspaceID: ws, Kind: AttentionBroadcastHeld, ObjectType: AttentionObjectBroadcast,
			ObjectID: "2001", StartedAt: at.Add(-time.Hour),
		}
		if name == NameAttentionResolved {
			ev.ResolvedAt = &at
		}
		return ev
	case *AuditEntry:
		*ev = AuditEntry{
			WorkspaceID: ws,
			Actor: Actor{Kind: ActorUser, ID: "1", Name: "Ada", Credential: Credential{
				Kind: CredentialPersonalToken, TokenID: "1", TokenName: "CI",
			}},
			Action: ActionWorkspaceUpdate, TargetType: workspace.Label, TargetID: strconv.FormatInt(ws, 10), TargetName: "Example",
			Diff:      map[string]any{"name": map[string]any{DiffTo: "Example"}},
			RequestID: "request-1", IP: "192.0.2.1", UserAgent: "example/1.0",
		}
		return ev
	}
	return &CollectedEvent{WorkspaceID: ws, ContactID: sampleContactID, Action: name, Properties: map[string]any{}, OccurredAt: at}
}

func sampleSent(ws int64, destination string) messageSent {
	return messageSent{
		WorkspaceID: ws, ContactID: sampleContactID, Email: sampleEmail, IntegrationID: sampleIntegration,
		Destination: destination, BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation,
		OutboundMessageID: sampleMessageID, Surface: "broadcast", SendingSource: sendingsource.KindBroadcasts,
	}
}

func sampleClick(ws int64, destination string, at time.Time, step *automationstep.Sent) LinkClick {
	return LinkClick{
		ObservedAt: at, WorkspaceID: ws, ContactID: sampleContactID, Destination: destination, IntegrationID: sampleIntegration,
		URL: sampleURL, BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation, OutboundMessageID: sampleMessageID,
		AutomationStep: step,
	}
}

// sampleTracking is the consent of the Channel whose action in actions is name.
func sampleTracking(ws int64, name string, actions map[channels.Channel]string, at time.Time) EngagementTracking {
	destinations := map[channels.Channel]string{channels.Email: sampleEmail, channels.SMS: samplePhone, channels.Telegram: "123456789"}
	for channel, action := range actions {
		if action == name {
			return EngagementTracking{
				WorkspaceID: ws, ContactID: sampleContactID, Channel: channel, Destination: destinations[channel],
				Provenance: "page", OccurredAt: at,
			}
		}
	}
	return EngagementTracking{WorkspaceID: ws}
}

// sampleOptOutsCarried is the sample of contact.opt_outs_carried: a Broadcasts and an Automation
// opt-out carried to a new address.
func sampleOptOutsCarried(ws int64, at time.Time) OptOutsCarried {
	return OptOutsCarried{
		WorkspaceID: ws, ContactID: sampleContactID, Channel: string(channels.Email), Email: sampleEmail,
		Sources: []CarriedSource{{Kind: sendingsource.KindBroadcasts}, {Kind: sendingsource.KindAutomation, AutomationID: sampleAutomation}},
		Via:     CarriedByAddressChange, ObservedAt: at,
	}
}
