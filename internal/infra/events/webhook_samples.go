package events

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// SampleWebhook is the delivery of a sample event of the type eventType in the Workspace, a test
// delivery a member sends to an endpoint: its payload has the shape a real event of that type has
// (the contract's <Type>WebhookEvent), with placeholder values, under the delivery id given. A type
// no System event, Audit entry or Needs attention change has is a customer's own action. channel is
// the sample's Channel, "" when none was chosen.
func (r *Registry) SampleWebhook(workspaceID int64, id, eventType string, channel channels.Channel, at time.Time) (WebhookDelivery, error) {
	ev := r.SampleEvent(workspaceID, eventType, channel, at)
	data, err := json.Marshal(ev)
	if err != nil {
		return WebhookDelivery{}, fmt.Errorf("events: marshal sample %q: %w", eventType, err)
	}
	// Every type shows an API token as the source of the change, a placeholder as the ids are, though a type
	// the app alone publishes says `system` in earnest: only that kind shows the whole shape.
	return r.WebhookDeliveryOf(Envelope{
		ID: id, Name: ev.EventName(), Version: ev.EventVersion(), WorkspaceID: workspaceID,
		OccurredAt: at, RecordedAt: at, Data: data, ChangeSource: TokenSource(CredentialAPIToken, SampleAPITokenID),
	})
}

// The placeholder values of a sample event the bus itself builds (a customer's own event), which a
// context's own samples (WebhookSampled) use as well.
const (
	SampleContactID = 1001
	SampleEmail     = "person@example.com"
	SamplePhone     = "+15555550100"
)

// SampleDestination is a sample event's destination on channel.
func SampleDestination(channel channels.Channel) string {
	switch channel {
	case channels.Email:
		return SampleEmail
	case channels.SMS, channels.WhatsApp:
		return SamplePhone
	case channels.Telegram:
		return "123456789"
	}
	return ""
}

// The placeholder ids that the sample events of several contexts share.
const (
	SampleBroadcastID   = 2001
	SampleAutomationID  = 3001
	SampleIntegrationID = 4001
	SampleMessageID     = 5001
	SampleAPITokenID    = 6001
)

// Sample is what a type needs to build its sample event: the Workspace, the name the sample has
// (a type that several names share says which), the moment, and the version and Step of an
// Automation message.
type Sample struct {
	WorkspaceID int64
	Name        string
	Channel     channels.Channel
	At          time.Time
	Step        *automationstep.Sent
}

// WebhookSampled is an optional capability of an event a Webhook endpoint receives: it fills itself
// as the sample event of its type, with every field set (SampleWebhook), so a context's events
// carry their own samples. An event without it is a customer's own.
type WebhookSampled interface {
	WebhookSample(s Sample) DomainEvent
}

// SampleEvent is an event of the type name with every field set, the way the type sets it.
func (r *Registry) SampleEvent(ws int64, name string, channel channels.Channel, at time.Time) DomainEvent {
	newEvent, known := r.ctors[name]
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
		return own.WebhookSample(Sample{WorkspaceID: ws, Name: name, Channel: channel, At: at, Step: step})
	}
	return &CollectedEvent{WorkspaceID: ws, ContactID: SampleContactID, Action: name, Properties: map[string]any{}, OccurredAt: at}
}

// WebhookSample is a sample Audit entry, a test delivery's (WebhookSampled).
func (*AuditEntry) WebhookSample(s Sample) DomainEvent {
	return &AuditEntry{
		WorkspaceID: s.WorkspaceID,
		// The token the sample delivery names as the source of the change.
		Actor:  APITokenActor(ActorToken{ID: SampleAPITokenID, Name: "CI"}),
		Action: auditaction.WorkspaceUpdate, TargetType: workspace.Label, TargetID: strconv.FormatInt(s.WorkspaceID, 10), TargetName: "Example",
		Diff:      map[string]any{"name": Became("Example")},
		RequestID: "request-1", IP: "192.0.2.1", UserAgent: "example/1.0",
	}
}
