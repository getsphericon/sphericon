package events

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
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
	WebhookSample(sample Sample) DomainEvent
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
