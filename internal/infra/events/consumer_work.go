package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
)

// WebhookDispatcher fans an event out to the workspace's matching webhook
// endpoints. The webhooks consumer delegates to it, keeping durable delivery
// (per-endpoint jobs, retries) in river.
type WebhookDispatcher interface {
	Dispatch(ctx context.Context, s *ent.Scoped, d WebhookDelivery) error
}

// webhookPayload is the public JSON delivered to endpoints (and signed), the contract's
// <Type>WebhookEvent: the event's type names the shape of its data (webhookShaped).
type webhookPayload struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	OccurredAt  time.Time `json:"occurredAt"`
	WorkspaceID string    `json:"workspaceId"`
	Subject     *string   `json:"subject"`
	ContactID   *string   `json:"contactId"`
	Data        any       `json:"data"`
}

// WebhookDelivery is what a Webhook endpoint receives for an event (ADR 0039): the name an
// endpoint selects it by, the id a receiver drops a repeated delivery by, and the public body,
// which is signed. Body builds it, so a dispatcher builds it only for an event an endpoint receives:
// most events reach none.
type WebhookDelivery struct {
	Name string
	ID   string
	Body func(ctx context.Context) ([]byte, error)
}

// WebhookDeliveryOf is the webhook delivery of the event of env. Endpoints select it by its
// semantic action (a customer's "purchase", "email.opened"), or by the envelope name for an
// event with no projection (an Audit entry).
func WebhookDeliveryOf(env Envelope) (WebhookDelivery, error) {
	ev, err := Decode(env)
	if err != nil {
		return WebhookDelivery{}, err
	}
	p, projected := ProjectionOf(ev)
	name := p.Action
	if !projected {
		name = env.Name
	}
	// An event with a natural upstream id (a provider notification) is delivered under it, so
	// a receiver that sees it twice can drop the second delivery.
	id := env.SourceID()
	body := func(context.Context) ([]byte, error) { return webhookBody(env, ev, p, name, id) }
	return WebhookDelivery{Name: name, ID: id, Body: body}, nil
}

// optInWebhook is an optional DomainEvent capability of an event without an Event row that an
// endpoint still receives when its filter names it (an Audit entry, ADR 0022).
type optInWebhook interface {
	webhookOptIn()
}

// ReachesWebhooks reports whether the published event may leave the platform through a Webhook
// endpoint: a live Event (history is recorded, never delivered: IsHistory), or an event an
// endpoint opts into (optInWebhook). An event of the Instance and a change told only to a
// Workspace's people leave through none.
func ReachesWebhooks(p Published) bool {
	if _, optIn := p.Event.(optInWebhook); optIn {
		return true
	}
	return p.Projected && !IsHistory(p.Envelope)
}

// webhookBody is the public body of a webhook delivery (webhookPayload).
func webhookBody(env Envelope, ev DomainEvent, p Projection, name, id string) ([]byte, error) {
	shaped, ok := ev.(webhookShaped)
	if !ok {
		return nil, fmt.Errorf("events: %q has no webhook data", env.Name)
	}
	body, err := json.Marshal(webhookPayload{
		ID:          id,
		Type:        name,
		OccurredAt:  env.OccurredAt.UTC(),
		WorkspaceID: publicID(env.WorkspaceID),
		Subject:     textOrNull(p.Subject),
		ContactID:   publicIDOrNull(p.ContactID),
		Data:        shaped.webhookShape(),
	})
	if err != nil {
		return nil, fmt.Errorf("marshal webhook payload: %w", err)
	}
	return body, nil
}

// PropertiesBound is the most JSON an Event's properties may weigh to be shown to a Rule or copied
// onto an Enrollment (#752): the per-event limit ingest applies by default, so ingest already refuses
// larger customer events. A larger one reaching a Rule or an Enrollment anyway has no properties,
// for the Condition and for the Firing's Actions alike, and for every step of the Enrollment, so a
// Rule never decides on a value its Actions could not template, and neither a job row nor an
// Enrollment's row grows without limit.
const PropertiesBound = 32 << 10

// BoundedProperties is the view of an Event's properties that a Rule evaluates, a Firing keeps and
// an Enrollment copies: the properties themselves, or nil when they weigh more than
// PropertiesBound. Every path that shows properties to a Rule (the consumer, Evaluate, a dry run)
// or copies them onto an Enrollment goes through it.
func BoundedProperties(props map[string]any) map[string]any {
	if len(props) == 0 {
		return props
	}
	if encoded, err := json.Marshal(props); err != nil || len(encoded) > PropertiesBound {
		return nil
	}
	return props
}

// WebhookTypes are the event types a Webhook endpoint may receive besides a customer's own
// actions, sorted: the System events' actions and the events an endpoint opts into. Each is a
// variant of the contract's WebhookEvent. The Instance activity's event is kept for Event reads and
// never delivered (journalAndQueueConsumers), so it is no type.
func WebhookTypes() []string {
	var types []string
	for _, name := range Names() {
		ev := registry[name]()
		_, projected := ev.(Projected)
		_, optIn := ev.(optInWebhook)
		if (projected && name != NameCollected && name != nameActivityRecorded) || optIn {
			types = append(types, name)
		}
	}
	return types
}
