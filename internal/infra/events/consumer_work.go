package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// WebhookDispatcher fans an event out to the workspace's matching webhook
// endpoints. The webhooks consumer delegates to it, keeping durable delivery
// (per-endpoint jobs, retries) in river.
type WebhookDispatcher interface {
	Dispatch(ctx context.Context, s *scoped.Scoped, d WebhookDelivery) error
}

// webhookPayload is the public JSON delivered to endpoints (and signed), the contract's
// <Type>WebhookEvent: the event's type names the shape of its data (WebhookShaped).
type webhookPayload struct {
	ID           string           `json:"id"`
	Type         string           `json:"type"`
	OccurredAt   time.Time        `json:"occurredAt"`
	WorkspaceID  string           `json:"workspaceId"`
	Subject      *string          `json:"subject"`
	ContactID    *string          `json:"contactId"`
	ChangeSource changeSourceData `json:"changeSource"`
	Data         any              `json:"data"`
}

// WebhookDelivery is what a Webhook endpoint receives for an event (ADR 0039): the name an
// endpoint selects it by, the id a receiver drops a repeated delivery by, and the public body,
// which is signed. Body builds it, so a dispatcher builds it only for an event an endpoint receives:
// most events reach none.
type WebhookDelivery struct {
	Name     string
	Channel  channels.Channel
	Explicit bool
	ID       string
	// ContactID is the Contact the event names by id (its projection's), 0 for one that names none:
	// an Audit entry, an event that names only a Destination, contact.erased itself, whose Contact
	// is never stored. No delivery is kept about a Contact found gone (ADR 0021).
	ContactID int64
	// ChangeSource is what made the change (Envelope.ChangeSource), by which an endpoint leaves out the
	// changes of the API tokens it names (ADR 0420). The body says it to the receiver (ADR 0421).
	ChangeSource ChangeSource
	Body         func(ctx context.Context) ([]byte, error)
}

// WebhookDeliveryOf is the webhook delivery of the event of env. Endpoints select it by its
// semantic action (a customer's "purchase", "email.opened"), or by the envelope name for an
// event with no projection (an Audit entry).
func (r *Registry) WebhookDeliveryOf(env Envelope) (WebhookDelivery, error) {
	ev, err := r.Decode(env)
	if err != nil {
		return WebhookDelivery{}, err
	}
	return webhookDeliveryOf(env, ev), nil
}

// LiveWebhookDeliveryOf checks the current policy again before dispatching a queued event.
func (r *Registry) LiveWebhookDeliveryOf(env Envelope) (WebhookDelivery, bool, error) {
	ev, err := r.Decode(env)
	if err != nil {
		return WebhookDelivery{}, false, err
	}
	if !ReachesWebhooks(PublishedOf(env, ev)) {
		return WebhookDelivery{}, false, nil
	}
	return webhookDeliveryOf(env, ev), true, nil
}

func webhookDeliveryOf(env Envelope, ev DomainEvent) WebhookDelivery {
	p, projected := ProjectionOf(ev)
	name := p.Action
	if !projected {
		name = env.Name
	}
	// An event with a natural upstream id (a provider notification) is delivered under it, so
	// a receiver that sees it twice can drop the second delivery.
	id := env.SourceID()
	body := func(context.Context) ([]byte, error) { return webhookBody(env, ev, p, name, id) }
	_, explicit := ev.(OptInWebhook)
	return WebhookDelivery{
		Name: name, Channel: systemevent.ChannelOf(name, p.Properties["channel"]), Explicit: explicit, ID: id,
		ContactID: p.ContactID, ChangeSource: env.ChangeSource, Body: body,
	}
}

// OptInWebhook is an optional DomainEvent capability of an event without an Event row that an
// endpoint still receives when its filter names it (an Audit entry, ADR 0022).
type OptInWebhook interface {
	WebhookOptIn()
}

// ReachesWebhooks reports whether the published event may leave the platform through a Webhook
// endpoint: a live Event (history is recorded, never delivered: IsHistory), or an event an
// endpoint opts into (OptInWebhook). An event of the Instance and a change told only to a
// Workspace's people leave through none.
func ReachesWebhooks(p Published) bool {
	if IsHistory(p.Envelope) {
		return false
	}
	if _, optIn := p.Event.(OptInWebhook); optIn {
		return true
	}
	if !p.Projected {
		return false
	}
	if _, customer := p.Event.(*CollectedEvent); customer {
		if systemevent.IsInstanceActivity(p.Projection.Action) {
			return p.FromInstance()
		}
		return !systemevent.ReservedAction(p.Projection.Action)
	}
	v, system := systemevent.ForAction(p.Projection.Action)
	if !system {
		return false
	}
	channel := systemevent.ChannelOf(p.Projection.Action, p.Projection.Properties["channel"])
	if channel != "" {
		return v.Allows(systemevent.UseWebhook, []channels.Channel{channel})
	}
	return v.Allows(systemevent.UseWebhook, nil)
}

// webhookBody is the public body of a webhook delivery (webhookPayload).
func webhookBody(env Envelope, ev DomainEvent, p Projection, name, id string) ([]byte, error) {
	shaped, ok := ev.(WebhookShaped)
	if !ok {
		return nil, fmt.Errorf("events: %q has no webhook data", env.Name)
	}
	body, err := json.Marshal(webhookPayload{
		ID:           id,
		Type:         name,
		OccurredAt:   env.OccurredAt.UTC(),
		WorkspaceID:  PublicID(env.WorkspaceID),
		Subject:      TextOrNull(p.Subject),
		ContactID:    PublicIDOrNull(p.ContactID),
		ChangeSource: env.ChangeSource.data(),
		Data:         shaped.WebhookShape(),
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

// ExactProperties are the properties of the stored Event of the id, each number as the json.Number it
// was sent as, where the row ent reads has a float64: what is copied from an Event, or judged as its
// copy will be, is read here. None for an Event with no properties, or no longer stored.
func ExactProperties(ctx context.Context, s *scoped.Scoped, id int64) (map[string]any, error) {
	read, err := db.ExactDocuments[map[string]any](ctx, s.Event().Query().Where(event.ID(id)).Modify, event.FieldProperties)
	return read[id], err
}

// WebhookTypes are the event types a Webhook endpoint may receive besides a customer's own
// actions, sorted: the System events' actions and the events an endpoint opts into. Each is a
// variant of the contract's WebhookEvent.
func (r *Registry) WebhookTypes() []string {
	var types []string
	for _, name := range r.Names() {
		ev := r.ctors[name]()
		_, projected := ev.(Projected)
		_, optIn := ev.(OptInWebhook)
		if (projected && name != NameCollected) || optIn {
			types = append(types, name)
		}
	}
	return types
}
