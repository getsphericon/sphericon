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

// The placeholder values of a sample event, which a context's own samples (WebhookSampled) use as well.
const (
	SampleContactID   = 1001
	SampleEmail       = "person@example.com"
	SamplePhone       = "+15555550100"
	SampleBroadcastID = 2001
	SampleAutomation  = 3001
	SampleIntegration = 4001
	SampleMessageID   = 5001
	SampleURL         = "https://example.com/offer"
)

// Sample is what a type needs to build its sample event: the Workspace, the name the sample has
// (a type that several names share says which), the moment, and the version and Step of an
// Automation message.
type Sample struct {
	WorkspaceID int64
	Name        string
	At          time.Time
	Step        *automationstep.Sent
}

// WebhookSampled is an optional capability of an event a Webhook endpoint receives: it fills itself
// as the sample event of its type, with every field set (SampleWebhook), so a context's events
// carry their own samples. An event without it is built by the cases of sampleEvent.
type WebhookSampled interface {
	WebhookSample(Sample) DomainEvent
}

// sampleEvent is an event of the type name with every field set, the way the type sets it.
//
//nolint:gocyclo // one case per event type a Webhook endpoint receives, flat on purpose
func sampleEvent(ws int64, name string, at time.Time) DomainEvent {
	newEvent, known := current().lookup(name)
	if !known {
		return &CollectedEvent{
			WorkspaceID: ws, ContactID: SampleContactID, VisitorID: "visitor-1", SubjectID: "customer-1",
			Action: name, Email: SampleEmail, Phone: SamplePhone, Properties: map[string]any{"plan": "pro"},
			OccurredAt: at,
		}
	}
	step := &automationstep.Sent{Version: 1}
	step.VersionID, step.StepID = 1, automationstep.NewID()
	sampled := newEvent()
	if own, ok := sampled.(WebhookSampled); ok {
		return own.WebhookSample(Sample{WorkspaceID: ws, Name: name, At: at, Step: step})
	}
	switch ev := sampled.(type) {
	case *ContactCreated:
		*ev = ContactCreated{WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail}
		return ev
	case *ContactErased:
		*ev = ContactErased{
			WorkspaceID: ws, SubjectID: "customer-1", IdentifierKind: "email", RequesterKind: ActorAPIToken, RequesterID: 1,
			ContactID: SampleContactID, Visitors: []visitornamespace.Visitor{{VisitorID: "visitor-1", Namespace: visitornamespace.Tracker}},
			EmailHash: "5d41402abc4b2a76b9719d911017c592", PhoneHash: "7d793037a0760186574b0282f2f435e7",
		}
		return ev
	case *MarketingConfirmed:
		*ev = MarketingConfirmed{
			WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Provenance: "imported", IP: "192.0.2.1",
			Wording: "Send me offers", Source: "checkout", Brand: "Example",
		}
		return ev
	case *SmsConfirmed:
		*ev = SmsConfirmed{
			WorkspaceID: ws, ContactID: SampleContactID, Phone: SamplePhone, Provenance: "imported",
			Wording: "Text me offers", Source: "checkout", Brand: "Example",
		}
		return ev
	case *ContactTagChange:
		*ev = ContactTagChange{Action: name, WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Tag: "vip"}
		return ev
	case *ContactFieldChanged:
		*ev = ContactFieldChanged{WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Key: "plan", Value: "pro"}
		return ev
	case *EnrollmentChange:
		*ev = EnrollmentChange{Action: name, WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, AutomationID: SampleAutomation}
		return ev
	case *BindingChange:
		*ev = BindingChange{Action: name, WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, IntegrationID: SampleIntegration}
		return ev
	case *TelegramReceived:
		*ev = TelegramReceived{WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, IntegrationID: SampleIntegration, Text: "Hello"}
		return ev
	case *TelegramUnsubscribed:
		*ev = TelegramUnsubscribed{
			WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Destination: "123456789", IntegrationID: SampleIntegration,
			Via: UnsubscribedByButton, BroadcastID: SampleBroadcastID, AutomationID: SampleAutomation,
		}
		return ev
	case *SmsUnsubscribed:
		*ev = SmsUnsubscribed{
			WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Phone: SamplePhone, Via: UnsubscribedByKeyword,
			BroadcastID: SampleBroadcastID, AutomationID: SampleAutomation,
		}
		return ev
	case *EmailResubscribed:
		*ev = EmailResubscribed{
			WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Source: sendingsource.KindEverything,
			Via: ResubscribedViaConfirmation, ObservedAt: at,
		}
		return ev
	case *TelegramResubscribed:
		*ev = TelegramResubscribed{WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Destination: "123456789", IntegrationID: SampleIntegration, ObservedAt: at}
		return ev
	case *ConsentSuperseded:
		*ev = ConsentSuperseded{
			WorkspaceID: ws, ContactID: SampleContactID, Email: SampleEmail, Phone: SamplePhone, Channel: string(channels.Email),
			Observation: ObservationStop, Via: UnsubscribedByLink, Provenance: "page", IntegrationID: SampleIntegration, ObservedAt: at,
		}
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
	return &CollectedEvent{WorkspaceID: ws, ContactID: SampleContactID, Action: name, Properties: map[string]any{}, OccurredAt: at}
}

// sampleTracking is the consent of the Channel whose action in actions is name.
func sampleTracking(ws int64, name string, actions map[channels.Channel]string, at time.Time) EngagementTracking {
	destinations := map[channels.Channel]string{channels.Email: SampleEmail, channels.SMS: SamplePhone, channels.Telegram: "123456789"}
	for channel, action := range actions {
		if action == name {
			return EngagementTracking{
				WorkspaceID: ws, ContactID: SampleContactID, Channel: channel, Destination: destinations[channel],
				Provenance: "page", OccurredAt: at,
			}
		}
	}
	return EngagementTracking{WorkspaceID: ws}
}
